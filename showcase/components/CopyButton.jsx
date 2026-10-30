"use client";

import { useEffect, useRef, useState } from "react";

async function copyText(text) {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Clipboard permissions can fail even when the API exists; try the legacy path below.
    }
  }

  const field = document.createElement("textarea");
  const activeElement = document.activeElement;
  field.value = text;
  field.setAttribute("readonly", "");
  field.setAttribute("aria-hidden", "true");
  field.style.position = "fixed";
  field.style.left = "-9999px";
  field.style.top = "0";
  document.body.appendChild(field);

  let copied = false;
  try {
    field.focus();
    field.select();
    field.setSelectionRange(0, field.value.length);
    copied = document.execCommand("copy");
  } catch {
    copied = false;
  } finally {
    field.remove();
    if (activeElement instanceof HTMLElement) activeElement.focus();
  }
  return copied;
}

export default function CopyButton({ text, label = "COPY", ariaLabel }) {
  const [status, setStatus] = useState("");
  const timerRef = useRef(null);

  useEffect(() => () => window.clearTimeout(timerRef.current), []);

  async function handleCopy() {
    window.clearTimeout(timerRef.current);
    setStatus("Copying…");
    const copied = await copyText(text);
    window.clearTimeout(timerRef.current);
    setStatus(copied ? "Copied" : "Copy failed — select the code to copy");
    timerRef.current = window.setTimeout(() => setStatus(""), copied ? 1600 : 3200);
  }

  return (
    <button className="copy-button" type="button" onClick={handleCopy} disabled={status === "Copying…"} aria-label={ariaLabel || label}>
      <span role="status" aria-live="polite" aria-atomic="true">{status || label}</span>
    </button>
  );
}
