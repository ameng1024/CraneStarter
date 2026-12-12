"use client";

import { Check, Copy, Terminal } from "lucide-react";
import { useEffect, useState } from "react";

export function Command({ code }: { code: string }) {
    const [status, setStatus] = useState<"idle" | "done" | "failed">("idle");

    useEffect(() => {
        if (status === "idle") return;
        const timer = window.setTimeout(() => setStatus("idle"), 3000);
        return () => window.clearTimeout(timer);
    }, [status]);

    async function copy() {
        try {
            await navigator.clipboard.writeText(code);
            setStatus("done");
        } catch {
            setStatus("failed");
        }
    }

    return (
        <div className="command">
            <div className="command-bar">
                <span>
                    <Terminal size={17} /> Shell
                </span>
                <button type="button" onClick={copy} aria-live="polite">
                    {status === "done" ? <Check size={15} /> : <Copy size={15} />}
                    {status === "done" ? "已复制" : status === "failed" ? "请手动复制" : "复制命令"}
                </button>
            </div>
            <pre>
                <code>{code}</code>
            </pre>
        </div>
    );
}
