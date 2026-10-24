# Oracle for students, and what an Indian debit card actually costs

*Two questions, answered from the banks' and Oracle's own published documents.*

---

## Part 1: Oracle, if you are a student

### The good news: there is a real no-card path, and it is Oracle Academy

Oracle's own signup documentation lists who skips the card:

> **"Recognized Oracle users who sign up for Free Tier will see an accelerated onboarding flow with
> fewer verification steps and no requirement to enter a credit card. For example, students and
> educators in Oracle Academy**; attendees at Oracle CloudWorld; designated Oracle Groundbreaker
> Ambassadors; and prospective customers engaged with Oracle Sales."

**So being a student genuinely removes the card requirement** — not as a workaround, but as a
documented path.

### The catch, and it is a real one

From Oracle Academy's own learner page:

> **"Individual students may not join Oracle Academy as members."**

**You cannot join alone.** The **institution** has to be an Oracle Academy Institutional member, and
the **educator** signs up and provisions student accounts. Your college has to be in the programme.

**So the first thing to do is ask, not sign up.** Go to your department or placement cell and ask
one question: *"Is our college an Oracle Academy Institutional member?"*

**If the answer is yes**, you get the whole Always Free tier — **4 Ampere cores, 24 GB RAM, 200 GB
storage, 10 TB egress** — **plus US$300 of credits for one year**, with no card. That is the 24 GB
machine this project's runbook was written for, and it would run the cloud properly.

**If the answer is no**, the educator can start the membership process — it is free for institutions.
It is worth asking, because the alternative is a laptop.

### The other news: your debit card may work after all

I told you Oracle refuses Indian PIN debit cards. **That was half right**, and Oracle's own signup
guide has the missing half:

> **"Debit cards that have a major credit card logo (for example, Visa, Mastercard, Discover,
> American Express) and don't require a PIN number can be used to sign up for a free Oracle Cloud
> account."**

**An Indian Visa or Mastercard debit card used online does not require a PIN** — it uses OTP and
3-D Secure. So the "no PIN" condition is about the **card type**, and a Visa/Mastercard debit card
satisfies it. **What Oracle refuses is a PIN-only card** — a plain ATM card, or RuPay in many cases.

**Two things must be true, and the first is the one that catches people:**

1. **International transactions must be ENABLED on the card.** On Indian cards this is **OFF by
   default**, because of RBI rules. You have to turn it on yourself in the bank's app or net
   banking — usually under *Card Controls → International usage → Enable*. **If you do not do this,
   the $1 hold will be declined and Oracle will say the card is invalid.** It is not invalid; it is
   switched off.
2. **About ₹90 must be available.** Oracle places a **US$1 authorization hold**, released in 3–5
   days. It is not a charge, but it needs the rupee equivalent free on the card.

**So: a Visa/Mastercard debit card, international transactions enabled, ₹90 free.** That is a real
possibility, and it is worth trying before giving up on Oracle.

---

## Part 2: does keeping a card cost money?

**Short answer: the card usually does not. The account does, and that is where the money goes.**

### Axis Bank

| | |
|---|---|
| **Mastercard Debit Card** | **annual NIL, issuance NIL** |
| **Virtual Debit Card** | **annual NIL, issuance NIL** |
| PMJDY RuPay Debit Card | annual NIL, issuance NIL |
| Secure Plus | ₹300 + GST issuance **and ₹300 + GST every year** |
| Visa Platinum / Prime / RuPay Platinum | ₹200 + GST annually |
| Delight | ₹1,500 + GST annually |

**So Axis has genuinely free cards** — the Mastercard Debit Card and the Virtual Debit Card are both
NIL. **If you are paying Axis for a card, you are on the wrong variant.**

**The account is the cost.** Axis requires a **minimum average balance of ₹10,000** (semi-urban and
rural), and the non-maintenance charge is **₹6 per ₹100 of shortfall, capped at ₹300 per month**
(semi-urban) or ₹150 (rural). **Miss it every month and that is ₹3,600 a year — far more than any
card fee.**

### Canara Bank

| | |
|---|---|
| Enrollment fee | **NIL** |
| **Annual fee (Standard Mastercard)** | **₹200** |
| Platinum / Business | ₹500 + GST |
| RuPay Select | ₹1,000 + GST |
| Duplicate card (lost) | ₹150 |
| Green PIN regeneration | ₹23 + GST |

**Canara charges ₹200 a year for the standard card, and it is not waived.** The Mastercard Standard
is what you want, and it is a Visa/Mastercard — so it works for Oracle.

### Bandhan Bank — and this is the interesting one

**Bandhan has a genuinely free account with a genuinely free card:**

| account | minimum balance | card |
|---|---|---|
| **BSBDA** | **₹0** | **free RuPay card, no AMC** |
| **BSBDA-Small** | **₹0** | **free card, no AMC, no annual maintenance charges** |
| Standard Savings | **₹2,000** MAB | free card |
| Premium | ₹25,000 | ₹500 AMC |
| Elite | ₹5,00,000 | NIL issuance and AMC |

**Bandhan's BSBDA account is zero balance, has no annual maintenance charge, and comes with a free
card.** For "I have no money and I want a bank account with a card", **that is the answer, and
nothing else on this page is close.**

**But:** the BSBDA card is **RuPay**, and **RuPay will not work for Oracle** — Oracle needs a
Visa/Mastercard/Amex/Discover logo. **So Bandhan's free account is perfect for banking and useless
for Oracle.**

### So what actually costs money

| | cost |
|---|---|
| **The card, on a free variant** | **₹0** (Axis Mastercard, Axis Virtual, Bandhan BSBDA) |
| **The card, on a normal variant** | **₹200–₹1,500 a year** (Canara ₹200, Axis Secure Plus ₹300, Delight ₹1,500) |
| **Not maintaining the minimum balance** | **₹150–₹300 a month at Axis** — the real cost, and it dwarfs the card fee |
| **A zero-balance account (BSBDA / Jan Dhan)** | **₹0**, free card, no AMC |

**Two practical rules:** never pay an annual card fee when the bank has a NIL variant — ask to be
moved. And **a zero-balance BSBDA account has no MAB penalty at all**, which is the charge that
actually bites.

---

## What I would actually do, in order

**1. Ask your college about Oracle Academy.** It costs nothing to ask, and if the answer is yes you
get **24 GB of RAM, free, forever, with no card at all** — which is better than every option in
`DEPLOY-FREE.md`, and it runs the cloud the way the runbook describes. **This is the best outcome
available to you and it starts with one question to your department.**

**2. If that fails, try the Visa/Mastercard debit card.** Enable international transactions in your
bank's app first — that is the step that fails, not the card. Have ₹90 free. Axis Mastercard Debit
Card or Canara Mastercard Standard are the two that qualify.

**3. Meanwhile, do not wait for either.** Your own machine plus a Cloudflare Quick Tunnel works
today, needs no card, no bank, no international transaction, and no minimum balance. **A laptop with
8 GB runs more browsers than every free host in this document.** Start there, and treat Oracle as an
upgrade you are working toward rather than a prerequisite.

**The honest summary:** the free-tier clouds are gated behind a card for one reason — abuse
prevention — and the gate is real. **But your laptop has no gate, and it is where this project was
always meant to run.**
