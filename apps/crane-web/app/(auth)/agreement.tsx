"use client";

import { useId, useRef, useState } from "react";

const documents = {
  "user-agreement": "用户协议",
  "privacy-policy": "隐私政策",
} as const;

type DocumentName = keyof typeof documents;

export default function Agreement({
  checked,
  disabled,
  onChange,
}: {
  checked: boolean;
  disabled: boolean;
  onChange: (agreed: boolean) => void;
}) {
  const checkboxId = useId();
  const dialog = useRef<HTMLDialogElement>(null);
  const [reading, setReading] = useState<DocumentName | null>(null);

  function link(name: DocumentName) {
    return (
      <button
        className="agreement-link"
        type="button"
        aria-haspopup="dialog"
        onClick={() => {
          setReading(name);
          dialog.current?.showModal();
        }}
      >
        《{documents[name]}》
      </button>
    );
  }

  return (
    <>
      <div className="auth-check">
        <input
          id={checkboxId}
          checked={checked}
          disabled={disabled}
          type="checkbox"
          aria-label="同意用户协议和隐私政策"
          onChange={(event) => onChange(event.target.checked)}
        />
        <span>
          <label htmlFor={checkboxId}>我已阅读并同意</label>
          {link("user-agreement")}与{link("privacy-policy")}
        </span>
      </div>
      <dialog
        className="agreement-reader"
        ref={dialog}
        aria-label={reading ? documents[reading] : "协议"}
        onClose={() => setReading(null)}
      >
        {reading && (
          <>
            <div className="auth-row-between">
              <strong>{documents[reading]}</strong>
              <button type="button" className="agreement-link" onClick={() => dialog.current?.close()}>
                返回表单
              </button>
            </div>
            <iframe title={documents[reading]} src={`/legal/${reading}#reader`} />
          </>
        )}
      </dialog>
    </>
  );
}
