const facts = [
  ["01 / ENGINE", "A real Chrome or Chromium browser"],
  ["02 / INTERFACE", "MCP · CLI · Go · Python client"],
  ["03 / OWNERSHIP", "Run it on infrastructure you manage"],
  ["04 / SCOPE", "Browser I/O—not agent planning"],
];

export default function SignalStrip() {
  return (
    <div className="signal-strip" aria-label="Project facts">
      <div className="wrap signal-grid">
        {facts.map(([label, value]) => (
          <div className="signal" key={label}>
            <strong>{label}</strong>
            <span>{value}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
