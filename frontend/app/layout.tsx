import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Pitch - ワールドカップ紙芝居",
  description: "過去のワールドカップの名勝負を紙芝居で読む",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="ja">
      <body>{children}</body>
    </html>
  );
}
