package openwebhands

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

type agentTargetDriver interface {
	AgentBindTarget(context.Context, string, string, string, int) (string, error)
	AgentCount(context.Context, string) (int, error)
	AgentInspect(context.Context, string, string, string) (any, error)
}

// BindAgentTarget resolves CSS or an explicit semantic query to one live node.
func (p *Page) BindAgentTarget(ctx context.Context, kind, value, name string, index int) (string, error) {
	driver, ok := p.tab.(agentTargetDriver)
	if !ok {
		return "", fmt.Errorf("driver does not support strict agent targets")
	}
	return driver.AgentBindTarget(ctx, kind, value, name, index)
}
func (p *Page) AgentCount(ctx context.Context, selector string) (int, error) {
	driver, ok := p.tab.(agentTargetDriver)
	if !ok {
		return 0, fmt.Errorf("driver does not support strict agent targets")
	}
	return driver.AgentCount(ctx, selector)
}
func (p *Page) InspectAgentTarget(ctx context.Context, identifier, property, attribute string) (any, error) {
	driver, ok := p.tab.(agentTargetDriver)
	if !ok {
		return nil, fmt.Errorf("driver does not support strict agent targets")
	}
	return driver.AgentInspect(ctx, identifier, property, attribute)
}
func (l *PageLocator) AgentFocus(ctx context.Context) error {
	return l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		if err := el.Focus(ctx); err != nil {
			return err
		}
		focused, err := el.EvalBool(ctx, `()=>this.matches(':focus')||this.getRootNode().activeElement===this`)
		if err != nil {
			return err
		}
		if !focused {
			return fmt.Errorf("target did not receive focus")
		}
		return nil
	})
}
func (l *PageLocator) AgentSelect(ctx context.Context, values []string, by string) error {
	return l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		actor, ok := el.(interface {
			AgentSelect(context.Context, []string, string) error
		})
		if !ok {
			return fmt.Errorf("driver does not support strict select")
		}
		return actor.AgentSelect(ctx, values, by)
	})
}
func (l *PageLocator) AgentClick(ctx context.Context, button string, count int) error {
	return l.page.followActivation(ctx, func() error {
		return l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
			if actor, ok := el.(interface {
				AgentClick(context.Context, string, int) error
			}); ok {
				return actor.AgentClick(ctx, button, count)
			}
			if button == "left" && count == 1 {
				return el.Click(ctx)
			}
			return fmt.Errorf("driver does not support this click gesture")
		})
	})
}

// AgentEdit refuses wrong controls and read-only inputs before any input.
func (l *PageLocator) AgentEdit(ctx context.Context, value string, replace bool) error {
	return l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		editable, err := el.EvalBool(ctx, `()=> {
   if(this.readOnly||this.getAttribute('aria-readonly')==='true')return false;
   if(this.isContentEditable)return true;
   if(this.tagName==='TEXTAREA')return true;
   return this.tagName==='INPUT'&&['text','search','email','password','tel','url','number'].includes(this.type);
  }`)
		if err != nil {
			return err
		}
		if !editable {
			return fmt.Errorf("target is not an editable text control")
		}
		if replace {
			return el.Input(ctx, value)
		}
		typist, ok := el.(interface {
			AgentType(context.Context, string) error
		})
		if !ok {
			return fmt.Errorf("driver does not support append typing")
		}
		return typist.AgentType(ctx, value)
	})
}

// AgentCheck validates the control type and verifies the observed state rather
// than clicking any element that happens to have a missing checked property.
func (l *PageLocator) AgentCheck(ctx context.Context, want bool) error {
	return l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
		valid, err := el.EvalBool(ctx, `()=> (this.tagName==='INPUT'&&['checkbox','radio'].includes(this.type))||['checkbox','radio','switch','menuitemcheckbox','menuitemradio'].includes(this.getAttribute('role'))`)
		if err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("target is not a checkbox, radio or switch")
		}
		const checkedJS = `()=> 'checked' in this?!!this.checked:this.getAttribute('aria-checked')==='true'`
		checked, err := el.EvalBool(ctx, checkedJS)
		if err != nil {
			return err
		}
		if checked == want {
			return nil
		}
		if !want {
			radio, err := el.EvalBool(ctx, `()=>this.type==='radio'||this.getAttribute('role')==='radio'||this.getAttribute('role')==='menuitemradio'`)
			if err != nil {
				return err
			}
			if radio {
				return fmt.Errorf("a selected radio cannot be unchecked directly")
			}
		}
		if err := el.Click(ctx); err != nil {
			return err
		}
		actual, err := el.EvalBool(ctx, checkedJS)
		if err != nil {
			return err
		}
		if actual != want {
			return fmt.Errorf("requested checked state did not persist")
		}
		return nil
	})
}

func (l *PageLocator) AgentPress(ctx context.Context, key string) error {
	action := func() error {
		return l.page.tab.Act(ctx, l.identifier(), func(el contracts.Actable) error {
			if err := el.Focus(ctx); err != nil {
				return err
			}
			focused, err := el.EvalBool(ctx, `()=>this.matches(':focus')||this.getRootNode().activeElement===this`)
			if err != nil {
				return err
			}
			if !focused {
				return fmt.Errorf("target did not receive focus")
			}
			return l.page.tab.Keys(ctx, key)
		})
	}
	if activationKey(key) {
		return l.page.followActivation(ctx, action)
	}
	return action()
}

func (l *PageLocator) AgentUpload(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("upload needs at least one file")
	}
	return l.page.tab.ActLight(ctx, l.identifier(), func(el contracts.Actable) error {
		file, err := el.EvalBool(ctx, `()=>this.tagName==='INPUT'&&this.type==='file'&&!this.disabled`)
		if err != nil {
			return err
		}
		if !file {
			return fmt.Errorf("target is not an enabled file input")
		}
		return el.SetFiles(ctx, paths)
	})
}

func (p *Page) AgentDownload(ctx context.Context, target string) ([]byte, error) {
	driver, ok := p.tab.(interface {
		AgentDownload(context.Context, string) ([]byte, error)
	})
	if !ok {
		return nil, fmt.Errorf("driver does not support downloads")
	}
	return driver.AgentDownload(ctx, target)
}
func (p *Page) AgentDrag(ctx context.Context, source, dest string) error {
	driver, ok := p.tab.(interface {
		AgentDrag(context.Context, string, string) error
	})
	if !ok {
		return fmt.Errorf("driver does not support drag")
	}
	return driver.AgentDrag(ctx, source, dest)
}
