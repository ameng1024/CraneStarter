import { getLegalContent } from "./content";
import type { LegalBlock } from "./types";

function Block({ block }: { block: LegalBlock }) {
  switch (block.type) {
    case "p":
      return <p>{block.text}</p>;
    case "list":
      return (
        <ul>
          {block.items.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ul>
      );
    case "note":
      return <p className="legal-note">{block.text}</p>;
    case "table":
      return (
        <div className="legal-table-wrap">
          <table>
            <thead>
              <tr>
                {block.head.map((cell) => (
                  <th key={cell} scope="col">
                    {cell}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {block.rows.map((row) => (
                <tr key={row.join("|")}>
                  {row.map((cell, index) =>
                    index === 0 ? (
                      <th key={index} scope="row">
                        {cell}
                      </th>
                    ) : (
                      <td key={index} data-label={block.head[index]}>
                        {cell}
                      </td>
                    ),
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );
    default:
      return null;
  }
}

export function LegalBody({ slug }: { slug: string }) {
  const content = getLegalContent(slug);

  if (!content) {
    return (
      <p className="legal-note">
        本文件正在整理中，如需当前版本内容请通过 support@aurvis.com.cn 索取。
      </p>
    );
  }

  return (
    <div className="legal-content">
      <p className="legal-summary">{content.summary}</p>
      <p className="legal-meta">
        <span>更新日期 {content.updatedAt}</span>
        <span>生效日期 {content.effectiveAt}</span>
      </p>

      {content.sections.map((section, index) => (
        <section className="legal-section" key={section.heading}>
          <h2>
            <span className="legal-section-no">
              {String(index + 1).padStart(2, "0")}
            </span>
            {section.heading}
          </h2>
          {section.blocks.map((block, blockIndex) => (
            <Block key={blockIndex} block={block} />
          ))}
        </section>
      ))}
    </div>
  );
}
