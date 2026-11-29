import type { ReactElement } from "react";
import type { Metadata } from "next";
import LegalDocument from "../LegalDocument";

export const metadata: Metadata = {
  title: "Privacy Policy | NAUR",
};

export default function PrivacyPage(): ReactElement {
  return <LegalDocument file="privacy.md" />;
}
