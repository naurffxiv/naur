import type { ReactElement } from "react";
import type { Metadata } from "next";
import LegalDocument from "../LegalDocument";

export const metadata: Metadata = {
  title: "Terms of Service | NAUR",
};

export default function TermsPage(): ReactElement {
  return <LegalDocument file="terms.md" />;
}
