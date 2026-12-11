import type { Metadata } from "next";
import Script from "next/script";
import { FormValidation } from "@/components/ui/form-validation";
import "./validation.css";
import "@fontsource-variable/plus-jakarta-sans/wght.css";
import "./globals.css";
import "./management.css";
import "./student.css";
import "./teacher.css";
import "./curriculum.css";
import "./assessments.css";
import "./assignments.css";
import "./activity.css";

const themeScript = `(() => { try { const theme = localStorage.getItem("lms-theme") === "dark" ? "dark" : "light"; document.documentElement.dataset.theme = theme; document.documentElement.style.colorScheme = theme; } catch {} })();`;

export const metadata: Metadata = {
  title: { default: "Portal Akademik · SMK Citra Negara", template: "%s · SMK Citra Negara" },
  description: "Portal akademik terpadu SMK Citra Negara.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return <html lang="id" suppressHydrationWarning><head><Script id="theme-init" strategy="beforeInteractive">{themeScript}</Script></head><body><FormValidation />{children}</body></html>;
}
