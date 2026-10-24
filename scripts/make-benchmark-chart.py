#!/usr/bin/env python3
"""Draw assets/benchmark.png from the measured numbers.

Run from the repository root: python3 scripts/make-benchmark-chart.py
The numbers are pasted from the benchmark, not recomputed — a chart that quietly
regenerates its own inputs is a chart that can drift from the run it describes.

Every server was driven over its own protocol on the same four sites, on the same
Chrome build, at the same viewport. None of them needed an LLM: a page description
is produced by the browser layer, which is the layer under test.
"""
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

INK="#0B1220"; CARD="#101B2E"; TXT="#E6EDF3"; MUT="#8B98A5"
OWH="#2DD4BF"

SITES=["google.com","bing.com","wikipedia.org","github.com"]
LABELS=[s.split(".")[0] for s in SITES]

# payload per look, characters
DATA={
 "OpenWebHands":      ([1849,1701,2987,4769], OWH),
 "browser-use":       ([1140,2648,9762,3586], "#F59E0B"),
 "public-browser":    ([2832,1940,6912,6982], "#60A5FA"),
 "Chrome DevTools MCP":([3390,2434,108548,22280], "#A78BFA"),
 "Playwright MCP":    ([4095,5745,137095,48045], "#F472B6"),
}
# tool surface, characters (default surface for OpenWebHands)
SURFACE=[("OpenWebHands\n13 tools",5022,OWH),("browser-use\n16 tools",6008,"#F59E0B"),
         ("public-browser\n25 tools",20355,"#60A5FA"),("Playwright MCP\n25 tools",21343,"#F472B6"),
         ("Chrome DevTools MCP\n32 tools",31107,"#A78BFA")]

fig=plt.figure(figsize=(14,6.2),dpi=170,facecolor=INK)
gs=fig.add_gridspec(1,2,width_ratios=[1.85,1],wspace=0.22,left=0.055,right=0.985,top=0.78,bottom=0.14)

def style(ax,title):
    ax.set_facecolor(CARD)
    for s in ax.spines.values(): s.set_color("#233049")
    ax.tick_params(colors=MUT,labelsize=9)
    ax.set_title(title,color=TXT,fontsize=11.5,fontweight="bold",pad=12,loc="left")
    ax.grid(axis="y",color="#1B2740",linewidth=0.8)
    ax.set_axisbelow(True)

ax=fig.add_subplot(gs[0,0]); style(ax,"Payload per look, characters \u2014 lower is better (log scale)")
n=len(DATA); x=np.arange(len(SITES)); w=0.16
for i,(name,(vals,col)) in enumerate(DATA.items()):
    off=(i-(n-1)/2)*w
    ax.bar(x+off,vals,w,label=name,color=col)
ax.set_yscale("log")
ax.set_xticks(x); ax.set_xticklabels(LABELS,color=MUT,fontsize=10)
ax.set_ylim(700,300000)
ax.legend(frameon=False,labelcolor=TXT,fontsize=8.6,ncol=3,loc="upper left")
ax.set_yticks([1000,5000,20000,100000])
ax.set_yticklabels(["1k","5k","20k","100k"],color=MUT,fontsize=8.5)
# the two margins worth naming
# One label per rival, each above its own bar, at the height of that bar. Two
# labels stacked at the same x collided, which is what the first draft did.
ax.annotate("45.9\u00d7 vs Playwright",(2.48,137095),textcoords="offset points",xytext=(0,6),ha="center",color="#F472B6",fontsize=8.6,fontweight="bold")
ax.annotate("36.3\u00d7 vs DevTools",(2.32,108548),textcoords="offset points",xytext=(0,6),ha="center",color="#A78BFA",fontsize=8.6,fontweight="bold")
ax.annotate("3.3\u00d7",(2.16,9762),textcoords="offset points",xytext=(-16,7),ha="center",color="#F59E0B",fontsize=9,fontweight="bold")

ax=fig.add_subplot(gs[0,1]); style(ax,"Tool surface read first")
names=[s[0] for s in SURFACE]; vals=[s[1] for s in SURFACE]; cols=[s[2] for s in SURFACE]
y=np.arange(len(names))
ax.barh(y,vals,0.6,color=cols)
ax.set_yticks(y); ax.set_yticklabels(names,color=MUT,fontsize=8.4)
ax.invert_yaxis()
ax.set_xlim(0,36000)
ax.grid(axis="y",visible=False); ax.grid(axis="x",color="#1B2740",linewidth=0.8)
for i,v in enumerate(vals):
    ax.annotate(f"{v:,}",(v,i),textcoords="offset points",xytext=(6,0),va="center",color=TXT,fontsize=8.6)
ax.set_xlabel("17% smaller than browser-use",color=OWH,fontsize=9,fontweight="bold",loc="left",labelpad=10)

fig.suptitle("OpenWebHands vs the field  \u2014  four sites, five rivals, one browser",
             color=TXT,fontsize=15,fontweight="bold",x=0.055,ha="left",y=0.965)
fig.text(0.055,0.885,"One sample per site. Live pages move: bing.com measured 803\u20131,701 characters across runs of the same build. Every server got one warm-up navigation before measuring.",
         color=MUT,fontsize=9)
fig.text(0.985,0.028,"OpenWebHands is first or second on every site, and smallest on two \u2014 browser-use is smaller on google.com and github.com. Against public-browser it is 1.1\u20132.3\u00d7; against the two MCP incumbents 1.4\u201345.9\u00d7.",
         color=MUT,fontsize=8.6,ha="right")
fig.savefig("assets/benchmark.png",facecolor=INK)
print("assets/benchmark.png written")
