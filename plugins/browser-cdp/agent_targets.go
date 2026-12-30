package browser

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// A CSS/semantic selector is resolved once to an actual DOM backend node. A
// later action cannot retarget because a DOM query changed between resolution
// and clicking. Explicit first/last/nth are the only positional opt-ins.
type boundTarget struct {
	Document string
	Backend  proto.DOMBackendNodeID
	Frames   []proto.DOMBackendNodeID
}

func bindNode(page *rod.Page, backend proto.DOMBackendNodeID, frames []proto.DOMBackendNodeID) (string, error) {
	doc, err := documentIdentity(page)
	if err != nil {
		return "", err
	}
	if backend == 0 {
		return "", fmt.Errorf("element has no DOM identity")
	}
	raw, err := json.Marshal(boundTarget{doc, backend, frames})
	if err != nil {
		return "", err
	}
	return contracts.BoundRefPrefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func (t *CDPTab) resolveBoundTarget(ctx context.Context, identifier string) (*rod.Element, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(identifier, contracts.BoundRefPrefix))
	if err != nil {
		return nil, fmt.Errorf("invalid bound reference")
	}
	var b boundTarget
	if json.Unmarshal(raw, &b) != nil || b.Backend == 0 {
		return nil, fmt.Errorf("invalid bound reference")
	}
	page, err := t.agentPage(ctx)
	if err != nil {
		return nil, err
	}
	if len(b.Frames) != len(t.agentFrameChain) {
		return nil, fmt.Errorf("selector target is outside current frame")
	}
	for i, id := range b.Frames {
		if id != t.agentFrameChain[i] {
			return nil, fmt.Errorf("selector target is outside current frame")
		}
	}
	doc, err := documentIdentity(page)
	if err != nil || doc != b.Document {
		return nil, fmt.Errorf("selector target is stale; resolve it again")
	}
	result, err := (proto.DOMResolveNode{BackendNodeID: b.Backend}).Call(page)
	if err != nil || result == nil || result.Object == nil {
		return nil, fmt.Errorf("selector target is stale; resolve it again")
	}
	el, err := page.ElementFromObject(result.Object)
	if err != nil {
		return nil, fmt.Errorf("selector target is stale; resolve it again")
	}
	check, err := el.Eval(`() => this.isConnected && this.nodeType === 1 && this.ownerDocument === document`)
	if err != nil || check == nil || !check.Value.Bool() {
		return nil, fmt.Errorf("selector target is stale; resolve it again")
	}
	return el, nil
}

func (t *CDPTab) AgentBindTarget(ctx context.Context, kind, value, name string, index int) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	page, e := t.agentPage(ctx)
	if e != nil {
		return "", e
	}
	if kind == "role" || kind == "label" || kind == "text" {
		// Native accessible names, not first-match heuristics or fuzzy guesses.
		tree, err := (proto.AccessibilityGetFullAXTree{FrameID: page.FrameID}).Call(page)
		if err != nil {
			return "", err
		}
		var ids []proto.DOMBackendNodeID
		seen := map[proto.DOMBackendNodeID]bool{}
		for _, n := range tree.Nodes {
			if n.Ignored || n.BackendDOMNodeID == 0 || seen[n.BackendDOMNodeID] {
				continue
			}
			role, nm := axString(n.Role), axString(n.Name)
			matches := false
			switch kind {
			case "role":
				matches = strings.EqualFold(role, value) && (name == "" || strings.EqualFold(nm, name))
			case "label":
				matches = (role == "textbox" || role == "searchbox" || role == "combobox" || role == "checkbox" || role == "radio" || role == "switch" || role == "slider" || role == "spinbutton" || role == "listbox") && strings.EqualFold(nm, value)
			case "text":
				matches = actionableRole(role) && strings.EqualFold(nm, value)
			}
			if matches {
				seen[n.BackendDOMNodeID] = true
				ids = append(ids, n.BackendDOMNodeID)
			}
		}
		if len(ids) == 0 && kind == "text" {
			for _, n := range tree.Nodes {
				if n.Ignored || n.BackendDOMNodeID == 0 || seen[n.BackendDOMNodeID] {
					continue
				}
				role, nm := axString(n.Role), axString(n.Name)
				if strings.EqualFold(nm, value) && (role == "heading" || role == "paragraph" || role == "article" || role == "region" || role == "img" || role == "listitem" || role == "row") {
					seen[n.BackendDOMNodeID] = true
					ids = append(ids, n.BackendDOMNodeID)
				}
			}
		}
		if len(ids) == 0 {
			return "", fmt.Errorf("selector matched no element")
		}
		if len(ids) != 1 {
			return "", fmt.Errorf("selector is ambiguous: %d elements match; narrow it", len(ids))
		}
		return bindNode(page, ids[0], t.agentFrameChain)
	}
	var els rod.Elements
	var err error
	switch kind {
	case "css", "first", "last", "nth":
		els, err = page.Elements(value)
	case "placeholder", "alt", "title", "testid":
		attribute := kind
		if kind == "testid" {
			attribute = "data-testid"
		}
		// Fixed attribute names, values passed as JS data, never interpolated code.
		els, err = page.ElementsByJS(rod.Eval(`(attribute,value)=>Array.from(document.querySelectorAll("*")).filter(el=>el.getAttribute(attribute)===value)`, attribute, value))
	default:
		return "", fmt.Errorf("unsupported selector kind %q", kind)
	}
	if err != nil {
		return "", fmt.Errorf("invalid selector: %w", err)
	}
	if len(els) == 0 {
		return "", fmt.Errorf("selector matched no element")
	}
	switch kind {
	case "first":
		index = 0
	case "last":
		index = len(els) - 1
	case "nth":
		if index < 0 || index >= len(els) {
			return "", fmt.Errorf("selector index out of range")
		}
	default:
		if len(els) != 1 {
			return "", fmt.Errorf("selector is ambiguous: %d elements match; narrow it", len(els))
		}
		index = 0
	}
	node, err := els[index].Describe(0, false)
	if err != nil || node == nil {
		return "", fmt.Errorf("could not bind selector to a DOM node")
	}
	return bindNode(page, node.BackendNodeID, t.agentFrameChain)
}

func (t *CDPTab) AgentCount(ctx context.Context, selector string) (int, error) {
	if err := t.Ensure(ctx); err != nil {
		return 0, err
	}
	page, e := t.agentPage(ctx)
	if e != nil {
		return 0, e
	}
	els, err := page.Elements(selector)
	if err != nil {
		return 0, fmt.Errorf("invalid selector: %w", err)
	}
	return len(els), nil
}

// Read the exact node rather than converting it back into a positional XPath.
// The property and attribute are data. No free-form code is accepted here.
func (t *CDPTab) AgentInspect(ctx context.Context, identifier, property, attribute string) (any, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	var el *rod.Element
	var err error
	if strings.HasPrefix(identifier, contracts.AgentRefPrefix) {
		el, err = t.resolveAgentRefForRead(ctx, identifier)
	} else {
		el, err = t.resolveRod(ctx, identifier)
	}
	if err != nil {
		return nil, err
	}
	args := []any{property, attribute}
	if property == "read-html" {
		// Use Chrome's own layout-table classification, not a heuristic based
		// on missing headers. Pass resolved DOM objects to the inert serializer
		// so data tables retain their structure and layout tables flatten.
		page, pageErr := t.agentPage(ctx)
		if pageErr == nil {
			if ax, axErr := (proto.AccessibilityGetFullAXTree{FrameID: page.FrameID}).Call(page); axErr == nil && ax != nil {
				for _, n := range ax.Nodes {
					if len(args) >= 258 {
						break
					}
					if n.BackendDOMNodeID == 0 || axString(n.Role) != "LayoutTable" {
						continue
					}
					resolved, e := (proto.DOMResolveNode{BackendNodeID: n.BackendDOMNodeID}).Call(page)
					if e != nil || resolved == nil || resolved.Object == nil || resolved.Object.ObjectID == "" {
						continue
					}
					obj := resolved.Object
					args = append(args, obj)
					defer func() { _ = (proto.RuntimeReleaseObject{ObjectID: obj.ObjectID}).Call(page) }()
				}
			}
		}
	}
	result, err := el.Context(ctx).Eval(`(property,attribute,...layoutTables)=>{
  const visible=(el)=>{
   if(!el||!el.isConnected||!el.getClientRects().length)return false;
   for(let n=el;n;n=n.parentElement||n.getRootNode().host){
     if(n.getAttribute("aria-hidden")==="true"||n.hasAttribute("inert"))return false;
     const s=getComputedStyle(n);
     if(s.display==="none"||s.opacity==="0"||(n===el&&["hidden","collapse"].includes(s.visibility)))return false;
   }
   return true;
  };
  const enabled=(el)=>{
   if(el.matches(":disabled"))return false;
   for(let n=el;n;n=n.parentElement||n.getRootNode().host){
    if(n.getAttribute("aria-disabled")==="true"||n.hasAttribute("inert"))return false;
   }
   return true;
  };
  switch(property){
   case "text":{
    if(!visible(this))return "";
    const walk=document.createTreeWalker(this,NodeFilter.SHOW_TEXT);
    let out=[],n;
    while(n=walk.nextNode()){
      const p=n.parentElement;
      if(p&&!p.closest("script,style,noscript,template")&&visible(p)&&n.textContent.trim())out.push(n.textContent.trim());
    }
    return out.join(" ");
   }
   case "read-html":{
    if(!visible(this))return "";
    // Build inert markup, never execute page-provided scripts, copy arbitrary
    // attributes, read form values or load resources. Preserve visible prose,
    // headings, lists, tables, code and actual HTTP(S) link destinations.
    const d=document.implementation.createHTMLDocument("");
    const presentationTables=new Set(layoutTables);
    const isPresentation=(table)=>table&&(presentationTables.has(table)||["presentation","none"].includes(table.getAttribute("role")));
    const tags=new Set("H1 H2 H3 H4 H5 H6 P UL OL LI DL DT DD TABLE CAPTION THEAD TBODY TFOOT TR TH TD A EM STRONG B I S DEL STRIKE CODE PRE BLOCKQUOTE BR HR FIGURE FIGCAPTION DIV SECTION ARTICLE MAIN HEADER FOOTER NAV ASIDE SPAN SUB SUP".split(" "));
    const omit=new Set("SCRIPT STYLE NOSCRIPT TEMPLATE SVG CANVAS IFRAME OBJECT EMBED INPUT TEXTAREA SELECT OPTION".split(" "));
    let count=0;
    const visit=(node,out,depth)=>{
     if(++count>180000||depth>256)throw new Error("visible document is too large or deeply nested");
     if(node.nodeType===Node.TEXT_NODE){
      if(node.parentElement&&visible(node.parentElement))out.appendChild(d.createTextNode(node.textContent));
      return;
     }
     if(node.nodeType!==Node.ELEMENT_NODE)return;
     const tag=node.tagName,s=getComputedStyle(node);
     if(omit.has(tag)||node.hasAttribute("hidden")||node.hasAttribute("inert")||node.getAttribute("aria-hidden")==="true"||s.display==="none"||s.opacity==="0")return;
     if(tag==="IMG"){
      if(visible(node)&&node.getAttribute("alt"))out.appendChild(d.createTextNode("[Image: "+node.getAttribute("alt")+"]"));
      return;
     }
     let dest=out;
     if(tags.has(tag)&&visible(node)){
      dest=d.createElement(tag.toLowerCase());
      // Let the upstream table plugin flatten explicit layout tables; keep
      // actual data tables and captions. Do not guess from row count.
      if(tag==="TABLE"&&isPresentation(node))dest.setAttribute("role","presentation");
      if(tag==="A"){
       try{const u=new URL(node.getAttribute("href")||"",node.baseURI);if(node.hasAttribute("href")&&["http:","https:"].includes(u.protocol)&&!u.username&&!u.password)dest.setAttribute("href",u.href)}catch{}
      }
      for(const k of ["colspan","rowspan","start"]){const v=node.getAttribute(k);if(v&&/^\d{1,4}$/.test(v))dest.setAttribute(k,v)}
      out.appendChild(dest);
     }
     for(const child of node.childNodes)visit(child,dest,depth+1);
     // The converter flattens layout rows; keep neighboring cells legible.
     if((tag==="TD"||tag==="TH")&&isPresentation(node.closest("table"))&&node.nextElementSibling)dest.appendChild(d.createElement("br"));
     if(tag==="A"&&node.nextSibling?.nodeType===Node.ELEMENT_NODE&&node.nextSibling.tagName==="A")out.appendChild(d.createTextNode(" "));
    };
    visit(this,d.body,0);
    const html=d.body.innerHTML;
    if(html.length>4*1024*1024)throw new Error("visible document exceeds 4 MiB");
    return html;
   }
   case "html":return this.innerHTML;
   case "value":return "value" in this?String(this.value):null;
   case "attr":return this.getAttribute(attribute);
   case "visible":return visible(this);
   case "enabled":return enabled(this);
   case "checked":return "checked" in this?!!this.checked:this.getAttribute("aria-checked")==="true";
   case "box":{const r=this.getBoundingClientRect();return {x:r.x,y:r.y,width:r.width,height:r.height};}
   case "styles":{const s=getComputedStyle(this),out={};for(let i=0;i<s.length;i++){const n=s.item(i);out[n]=s.getPropertyValue(n);}return out;}
  }
  return null;
 }`, args...)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, fmt.Errorf("element inspection failed")
	}
	return result.Value.Val(), nil
}

// AgentSelect matches option labels or values exactly; validates every option
// before setting a value and dispatching the native select input/change events.
func (a actable) AgentSelect(ctx context.Context, values []string, by string) error {
	if by != "label" && by != "value" {
		return fmt.Errorf("select --by must be value or label")
	}
	x, err := a.contextElement(ctx).Eval(`(values,by)=>{
  if(this.tagName!=="SELECT")return "target is not a select";
  if(values.length>1&&!this.multiple)return "select does not allow multiple options";
  let picked=[];
  for(const v of values){
   const matches=Array.from(this.options).filter(o=>(by==="value"?o.value:o.label)===v);
   if(matches.length!==1)return matches.length?"ambiguous option":"option not found";
   if(matches[0].disabled||matches[0].parentElement?.disabled)return "option is disabled";
   picked.push(matches[0]);
  }
  let changed=false;
  for(const o of this.options){const want=picked.includes(o);if(want!==o.selected){o.selected=want;changed=true;}}
  if(changed){this.dispatchEvent(new Event("input",{bubbles:true}));this.dispatchEvent(new Event("change",{bubbles:true}));}
  if(Array.from(this.selectedOptions).some(o=>!picked.includes(o))||this.selectedOptions.length!==picked.length)return "selection did not persist";
  return "";
 }`, values, by)
	if err != nil {
		return err
	}
	if x == nil {
		return fmt.Errorf("select failed")
	}
	if msg := x.Value.Str(); msg != "" {
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// AgentType appends at the caret through trusted CDP input, rather than
// replacing the value or synthesizing a DOM event manually.
func (a actable) AgentType(ctx context.Context, text string) error {
	return a.contextElement(ctx).Input(text)
}
