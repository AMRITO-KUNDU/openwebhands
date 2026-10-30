const deploymentUrl = "https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/DEPLOYMENT.md";

const questions = [
  [
    "Does OpenWebHands decide what the agent should do?",
    "No. It does not include a built-in model, goal planner or autonomous task runner. Your external harness owns the decision loop; OpenWebHands provides browser I/O.",
  ],
  [
    "Where does the browser run?",
    "You run OpenWebHands and Chrome or Chromium on a machine or deployment you manage. There is no hosted browser service to sign up for.",
  ],
  [
    "Do I need an account or a model-provider API key?",
    "No cloud account or model-provider API key is required to use OpenWebHands. HTTP MCP still requires a bearer token to protect the server.",
  ],
  [
    "What if a browser session needs a person?",
    "OpenWebHands can hand off some QR, verification or other challenge steps with a live view when a human is needed. Challenge support is limited and not guaranteed; it does not grant permission to access a site. Follow the site’s rules and stop when access is denied.",
  ],
  [
    "Is the benchmark a product ranking?",
    "No. It describes six specific workflows, two runs per workflow and a specific shared controller. Other pages, harnesses and conditions may produce different outcomes; the benchmark source lists the methods and limits.",
  ],
];

export default function FaqSection() {
  return (
    <section className="section" id="faq">
      <div className="wrap">
        <div className="section-head">
          <div>
            <div className="eyebrow section-kicker">Clear answers, before you wire it in</div>
            <h2>Good questions.<br /><em>Short answers.</em></h2>
          </div>
        </div>
        <div className="faq-list">
          {questions.map(([question, answer], index) => (
            <details key={question} open={index === 0}>
              <summary>{question}</summary>
              <p>
                {answer}
                {index === 2 && <> See the <a href={deploymentUrl} target="_blank" rel="noreferrer">deployment guide</a> before exposing it beyond loopback.</>}
              </p>
            </details>
          ))}
        </div>
      </div>
    </section>
  );
}
