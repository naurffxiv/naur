import "@/app/[difficulty]/[[...slug]]/mdx.css";

import type { ReactElement } from "react";
import path from "path";
import { processMdx } from "@/app/[difficulty]/[[...slug]]/helpers";

// Renders a Markdown file from src/legal as a plain prose page
export default async function LegalDocument({
  file,
}: {
  file: string;
}): Promise<ReactElement> {
  const { default: Content } = await processMdx(
    path.join(process.cwd(), "src/legal", file),
  );

  return (
    <div className="flex justify-center px-4 py-8">
      <article className="w-full max-w-[90ch] prose prose-invert">
        <Content />
      </article>
    </div>
  );
}
