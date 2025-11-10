import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import Footer from "@/components/Footer";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "AU Lokale Skemaer - Find ledige lokaler på Aarhus Universitet",
  description: "Søg efter lokaler på Aarhus Universitet og se deres skemaer og tilgængelighed. Find hurtigt ledige lokaler.",
  keywords: "AU, Aarhus Universitet, lokaler, skema, booking, studie, læselokale, grupperum",
  authors: [{ name: "Mikkel Maae Østergaard", url: "https://mikkelmaae.dev" }],
  openGraph: {
    title: "AU Lokale Skemaer",
    description: "Find ledige lokaler på Aarhus Universitet",
    type: "website",
    locale: "da_DK",
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "WebApplication",
    "name": "AU Lokale Skemaer",
    "description": "Søg efter lokaler på Aarhus Universitet og se deres skemaer og tilgængelighed. Find hurtigt ledige lokaler.",
    "applicationCategory": "UtilityApplication",
    "operatingSystem": "Web",
    "offers": {
      "@type": "Offer",
      "price": "0",
      "priceCurrency": "DKK"
    },
    "author": {
      "@type": "Person",
      "name": "Mikkel Maae Østergaard",
      "url": "https://mikkelmaae.dev"
    },
    "inLanguage": "da-DK"
  };

  return (
    <html lang="da">
      <head>
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
        />
        <link rel="icon" href="/icon.png" />
      </head>
      <body
        className={`${geistSans.variable} ${geistMono.variable} antialiased`}
      >
        {children}
        <Footer />
      </body>
    </html>
  );
}
