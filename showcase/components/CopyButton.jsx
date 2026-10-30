"use client";

import { useState } from "react";

export default function CopyButton({ text, label = "COPY", ariaLabel }) {
  const [status, setStatus] = useState("");

  async function handleCopy() {
    let copied = false;
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(text);
        copied = true;
      } else {
        const field = document.createElement("textarea");
        field.value = text;
        field.setAttribute("readonly", "");
        field.style.position = "fixed";
        field.style.opacity = "0";
        document.body.appendChild(field);
        field.select();
        copied = document.execCommand("copy");
        field.remove();
      }
    } catch {
      copied = false;
    }

    setStatus(copied ? "COPIED" : "SELECT TO COPY");
    window.setTimeout(() => setStatus(""), 1600);
  }

  return (
    <button className="copy-button" type="button" onClick={handleCopy} aria-label={ariaLabel || label}>
      <span aria-live="polite">{status || label}</span>
    </button>
  );
}
