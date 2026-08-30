import type { Metadata } from "next";
import { Inter } from "next/font/google";
import GlobalProviders from "@/components/providers/global-providers";
import "@/globals.css";

// Inter self-hosted at build time (same typeface as the reference consoles).
const inter = Inter({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  variable: "--font-inter",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Courier Console",
  description: "courier notification service admin console",
};

export default function RootLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en" className={inter.variable}>
      <body className="h-full bg-background font-sans text-foreground antialiased">
        <GlobalProviders>
          <div className="flex h-screen w-screen">{children}</div>
        </GlobalProviders>
      </body>
    </html>
  );
}
