#!/usr/bin/env python3
"""Draw assets/benchmark.png from the measured numbers.

Run from the repository root: python3 scripts/make-benchmark-chart.py
The numbers are pasted from the benchmark, not recomputed — a chart that quietly
regenerates its own inputs is a chart that can drift from the run it describes.
"""
import matplotlib
matplotlib.use("Agg")
import matplotlib.pyplot as plt
import numpy as np

INK="#0B1220"; CARD="#101B2E"; OWH="#2DD4BF"; BU="#F59E0B"; TXT="#E6EDF3"; MUT="#8B98A5"
sites=["google.com","bing.com","wikipedia.org","github.com"]
pay_owh=[1681,1575,2987,4769]; pay_bu=[1140,2648,9762,3586]
spd_owh=[0.11,0.08,1.24,0.43]; spd_bu=[0.83,0.24,2.51,1.03]

fig=plt.figure(figsize=(13,5.4),dpi=170,facecolor=INK)
gs=fig.add_gridspec(1,3,width_ratios=[1.15,1.15,0.85],wspace=0.30,left=0.055,right=0.985,top=0.80,bottom=0.13)

def style(ax,title):
    ax.set_facecolor(CARD)
    for s in ax.spines.values(): s.set_color("#233049")
    ax.tick_params(colors=MUT,labelsize=9)
    ax.set_title(title,color=TXT,fontsize=11.5,fontweight="bold",pad=12,loc="left")
    ax.grid(axis="y",color="#1B2740",linewidth=0.8)
    ax.set_axisbelow(True)

x=np.arange(len(sites)); w=0.38
ax=fig.add_subplot(gs[0,0]); style(ax,"Payload per look (characters)")
ax.bar(x-w/2,pay_owh,w,label="OpenWebHands",color=OWH)
ax.bar(x+w/2,pay_bu,w,label="browser-use",color=BU)
ax.set_xticks(x); ax.set_xticklabels([s.split(".")[0] for s in sites],color=MUT,fontsize=9)
ax.legend(frameon=False,labelcolor=TXT,fontsize=9,loc="upper left")
for i,(a,b) in enumerate(zip(pay_owh,pay_bu)):
    if a<b: ax.annotate(f"{b/a:.1f}x",(i,min(a,b)),textcoords="offset points",xytext=(0,6),ha="center",color=OWH,fontsize=9,fontweight="bold")
    else:   ax.annotate(f"{a/b:.1f}x",(i,min(a,b)),textcoords="offset points",xytext=(0,6),ha="center",color=BU,fontsize=9,fontweight="bold")

ax=fig.add_subplot(gs[0,1]); style(ax,"Time to describe a page (seconds)")
ax.bar(x-w/2,spd_owh,w,label="OpenWebHands",color=OWH)
ax.bar(x+w/2,spd_bu,w,label="browser-use",color=BU)
ax.set_xticks(x); ax.set_xticklabels([s.split(".")[0] for s in sites],color=MUT,fontsize=9)
ax.legend(frameon=False,labelcolor=TXT,fontsize=9,loc="upper left")
for i,(a,b) in enumerate(zip(spd_owh,spd_bu)):
    ax.annotate(f"{b/a:.1f}x",(i,b),textcoords="offset points",xytext=(0,6),ha="center",color=OWH,fontsize=9,fontweight="bold")
ax.set_ylim(0,max(spd_bu)*1.22)

ax=fig.add_subplot(gs[0,2]); style(ax,"Tool surface (characters)")
ax.bar([0],[5022],0.5,color=OWH,label="OpenWebHands (default)")
ax.bar([1],[6008],0.5,color=BU,label="browser-use")
ax.set_xticks([0,1]); ax.set_xticklabels(["OpenWebHands\n13 tools","browser-use\n16 tools"],color=MUT,fontsize=8.5)
# The x labels already name the two bars, so a legend here would only collide
# with the annotation that carries the point.
ax.set_ylim(0,7000)
ax.annotate("17% smaller",(0,5022),textcoords="offset points",xytext=(0,7),ha="center",color=OWH,fontsize=9.5,fontweight="bold")

fig.suptitle("OpenWebHands vs browser-use  \u2014  measured, same sandbox, same Chrome",
             color=TXT,fontsize=15,fontweight="bold",x=0.055,ha="left",y=0.965)
fig.text(0.055,0.895,"One sample per site. Live pages move: bing.com measured 803\u20131,684 chars across four runs of the same build.",
         color=MUT,fontsize=9)
fig.text(0.985,0.035,"Speed: ours crosses a process boundary over JSON-RPC; theirs is in-process.  Secrets: browser-use puts a card number in the payload; we do not.",
         color=MUT,fontsize=8.5,ha="right")
fig.savefig("assets/benchmark.png",facecolor=INK)
print("benchmark.png written")
