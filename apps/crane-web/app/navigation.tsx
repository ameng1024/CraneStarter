"use client";

import { ArrowUpRight, Menu, X } from "lucide-react";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";

const links = [
    ["top", "首页"],
    ["capabilities", "核心功能"],
    ["architecture", "工程结构"],
    ["start", "快速开始"],
];

export function Navigation({ docs }: { docs: string }) {
    const [open, setOpen] = useState(false);
    const [active, setActive] = useState("top");
    const toggle = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        const sections = links.map(([id]) => document.getElementById(id));
        function highlight() {
            const atEnd =
                window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 2;
            const current = sections.filter(
                (section) => section && section.getBoundingClientRect().top <= 110
            );
            setActive(atEnd ? "start" : current.at(-1)?.id ?? "top");
        }
        highlight();
        window.addEventListener("scroll", highlight, { passive: true });
        window.addEventListener("resize", highlight);
        return () => {
            window.removeEventListener("scroll", highlight);
            window.removeEventListener("resize", highlight);
        };
    }, []);

    return (
        <nav
            aria-label="主导航"
            className="navigation"
            onBlur={(e) => {
                if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false);
            }}
            onKeyDown={(e) => {
                if (open && e.key === "Escape") {
                    setOpen(false);
                    toggle.current?.focus();
                }
            }}
        >
            <button
                type="button"
                className="menu-toggle"
                ref={toggle}
                aria-label={open ? "收起菜单" : "打开菜单"}
                aria-controls="nav-links"
                aria-expanded={open}
                onClick={() => setOpen(!open)}
            >
                {open ? <X /> : <Menu />}
            </button>
            <div
                className="nav-links"
                id="nav-links"
                data-open={open}
                onClick={() => setOpen(false)}
            >
                {links.map(([id, title]) => (
                    <a
                        key={id}
                        href={`#${id}`}
                        aria-current={id === active ? "location" : undefined}
                    >
                        {title}
                    </a>
                ))}
                <a href={docs} target="_blank" rel="noreferrer">
                    项目文档 <ArrowUpRight size={15} />
                </a>
                <Link className="mobile-link" href="/register">
                    注册账号
                </Link>
                <a className="mobile-link" href="/admin/">
                    管理后台 <ArrowUpRight size={16} />
                </a>
            </div>
        </nav>
    );
}
