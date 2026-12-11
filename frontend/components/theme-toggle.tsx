"use client";

import { useSyncExternalStore } from "react";
import { Icon } from "./icon";

type Theme = "light" | "dark";
const storageKey = "lms-theme";

function currentTheme(): Theme {
  return document.documentElement.dataset.theme === "dark" ? "dark" : "light";
}

function subscribeTheme(callback: () => void) {
  const observer = new MutationObserver(callback);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
  return () => observer.disconnect();
}

export function ThemeToggle() {
  const theme = useSyncExternalStore(
    subscribeTheme,
    currentTheme,
    () => "light",
  );

  function toggleTheme() {
    const next: Theme = currentTheme() === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    document.documentElement.style.colorScheme = next;
    localStorage.setItem(storageKey, next);
  }

  const dark = theme === "dark";
  return <button type="button" className="theme-toggle" onClick={toggleTheme} aria-label={dark ? "Gunakan mode terang" : "Gunakan mode gelap"} title={dark ? "Mode terang" : "Mode gelap"} suppressHydrationWarning>
    <Icon name={dark ? "sun" : "moon"} />
    <span className="theme-toggle-label">{dark ? "Terang" : "Gelap"}</span>
  </button>;
}
