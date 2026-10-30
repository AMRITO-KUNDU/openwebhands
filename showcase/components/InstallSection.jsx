import CopyButton from "./CopyButton";

const installCommands =
  "curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh\nopenwebhands init\nopenwebhands start";

const deploymentUrl = "https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/DEPLOYMENT.md";

export default function InstallSection() {
  return (
    <section className="section install-section" id="install">
      <div className="wrap install-grid">
        <div className="install-copy">
          <div className="eyebrow section-kicker">Start with your own machine</div>
          <h2>Bring your harness.<br /><em>Bring your browser.</em></h2>
          <p className="section-intro">Install the binary, initialize a protected config, then connect using the surface you prefer.</p>
          <a className="text-link" href={deploymentUrl} target="_blank" rel="noreferrer">
            See deployment and configuration choices <span aria-hidden="true">↗</span>
          </a>
        </div>
        <div className="install-box">
          <div className="code-top">
            <span>LINUX INSTALL · THEN INITIALIZE</span>
            <CopyButton text={installCommands} label="COPY COMMANDS" ariaLabel="Copy install and startup commands" />
          </div>
          <pre><code>{"# Install the published binary\n"}{"curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh\n\n"}{"# Create private config; then start the server\nopenwebhands init\nopenwebhands start"}</code></pre>
          <div className="install-details">
            <div className="detail-chip"><b>Browser required</b>Chrome or Chromium on the machine running OpenWebHands</div>
            <div className="detail-chip"><b>Model API key</b>Not required by OpenWebHands</div>
            <div className="detail-chip"><b>HTTP MCP</b>Configured bearer token required, even on loopback</div>
            <div className="detail-chip"><b>Build option</b>Build from source if you prefer</div>
          </div>
          <p className="install-safe">A browser layer, not a managed service. The browser makes requests to the sites you choose; optional integrations can have their own data flows.</p>
        </div>
      </div>
    </section>
  );
}
