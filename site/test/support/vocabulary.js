// The functions page of the repository, as the tests read it: by itself, not
// through the generator, so that both must agree.
import { readFileSync } from "node:fs";
import * as path from "node:path";
import { repoDir } from "./site.js";

/**
 * Returns the rows of docs/reference/builtins.md that hold a name, in page
 * order. Each has the heading above its table as "group", and its cells by
 * column, such as row["Evidence status"]. "Name" is without its backticks and
 * the link to the function's own file.
 */
export function vocabularyRows() {
  const rows = [];
  let group;
  let columns;
  for (const line of readFileSync(path.join(repoDir, "docs/reference/builtins.md"), "utf8").split(/\r?\n/)) {
    if (!line.startsWith("|")) {
      group = line.match(/^#+ (.*)/)?.[1] ?? group;
      columns = undefined;
      continue;
    }
    const cells = line.replace(/^\| | \|$/g, "").split(" | ");
    if (!columns) {
      columns = cells;
    } else if (columns.includes("Name") && !cells[0].startsWith("---")) {
      const row = Object.fromEntries(columns.map((column, i) => [column, cells[i]]));
      rows.push({ ...row, group, Name: row.Name.match(/`(\w+)`/)[1] });
    }
  }
  return rows;
}

/**
 * Returns the text between the heading of each group and its table, in page
 * order: [group, text]. A group without a table is one with smaller groups.
 */
export function groupTexts() {
  const page = readFileSync(path.join(repoDir, "docs/reference/builtins.md"), "utf8").replaceAll("\r\n", "\n");
  const [, groups] = page.match(/\n(## Operators\n[\s\S]*?)\n## Provenance\n/);
  return groups
    .split(/^#+ /m)
    .slice(1)
    .map((group) => {
      const [heading, ...lines] = group.split("\n");
      return [heading, plainText(lines.filter((line) => !line.startsWith("|")).join("\n"))];
    });
}

/** Returns what a reader sees of a piece of Markdown from the functions page. */
export function plainText(markdown) {
  return markdown
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/<\/?sub>|`/g, "")
    .replace(/\*\*(.*?):?\*\*/g, "$1") // the badge of a label drops its colon
    .replace(/\s+/g, " ")
    .trim();
}

/** Whether the row's name is no function: an operator word, or a block name such as for_next. Keywords and Control flow describe these. */
export function isStatementWord(row) {
  return ["and", "or", "not"].includes(row.Name) || row.group === "Conditions / Loops";
}

/** Whether the manual or a run vouches for a function, so that it has a page of its own. */
export function hasOwnPage(row) {
  return row["Evidence status"] !== "Neither label" && !isStatementWord(row);
}
