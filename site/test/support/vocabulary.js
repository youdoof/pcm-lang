// The files about functions in docs/reference/, as the tests read them: by
// themselves, not through the generator, so that both must agree.
import { readdirSync, readFileSync } from "node:fs";
import * as path from "node:path";
import { pageAddresses, repoDir } from "./site.js";

const reference = path.join(repoDir, "docs/reference");
const linesOf = (file) => readFileSync(path.join(reference, file), "utf8").split(/\r?\n/);

/**
 * Returns the names of docs/reference/functions/, one row for each file: "Name",
 * "group", "Description", "Notes" and "Evidence status" as in other-names.md,
 * "task", "labels", the evidence labels, "coversCard", whether these cover the
 * card and not the name alone, "warns", whether it has a warning, and "ownPage".
 */
function functionFiles() {
  return readdirSync(path.join(reference, "functions")).map((file) => {
    const [, ...lines] = linesOf(`functions/${file}`);
    const fields = {};
    for (const line of lines.slice(0, lines.indexOf("---"))) {
      const [, field, value] = line.match(/^(\w+): (.*)/) ?? [];
      if (field) {
        fields[field] = value.startsWith('"') ? JSON.parse(value) : value;
      }
    }
    const labels = fields.labels?.replace(/^\[|\]$/g, "").split(", ") ?? [];
    return {
      Name: fields.name,
      group: fields.group,
      task: fields.task,
      warns: fields.warning !== undefined,
      Description: fields.description ?? "—",
      Notes: fields.old_notes ?? "—",
      "Evidence status":
        ["Observed in CALYPSO", "Known from use", "Documented"].find((label) => labels.includes(label)) ??
        "Neither label",
      labels,
      coversCard: labels.length > 0 && fields.old_citation === undefined,
      ownPage: true,
    };
  });
}

/** Returns the rows of docs/reference/other-names.md, in page order. */
function otherNames() {
  const rows = [];
  let columns;
  let section;
  for (const line of linesOf("other-names.md")) {
    if (!line.startsWith("|")) {
      columns = undefined;
      section = line.match(/^## (.*)/)?.[1] ?? section;
      continue;
    }
    const cells = line.replace(/^\| | \|$/g, "").split(" | ");
    if (!columns) {
      columns = cells;
    } else if (!cells[0].startsWith("---")) {
      const row = Object.fromEntries(columns.map((column, i) => [column, cells[i]]));
      const status = row["Evidence status"] ?? "—";
      rows.push({
        ...row,
        group: section,
        Name: row.Name.replaceAll("`", ""),
        "Evidence status": status.replace("—", "Neither label"),
        labels: status === "—" ? [] : [status],
        ownPage: false,
      });
    }
  }
  return rows;
}

/**
 * Returns a row for every name, in the order of the list on the site: the groups
 * as in function-groups.md, and the names of each from A to Z, capitals first. The
 * names that are in no group follow, in the sections and the order of
 * other-names.md.
 */
export function vocabularyRows() {
  const rows = [...functionFiles(), ...otherNames()];
  const groups = groupTexts().map(([group]) => group);
  const inGroups = groups.flatMap((group) =>
    rows.filter((row) => row.group === group).sort((a, b) => (a.Name < b.Name ? -1 : 1)),
  );
  return [...inGroups, ...rows.filter((row) => !groups.includes(row.group))];
}

/**
 * Returns the text of each group in docs/reference/function-groups.md, in page
 * order and without its tasks: [group, text].
 */
export function groupTexts() {
  const [, ...groups] = linesOf("function-groups.md").join("\n").split(/^##+ /m);
  return groups.map((group) => {
    const [heading, ...lines] = group.split("\n");
    return [heading, plainText(lines.filter((line) => !line.startsWith("- ")).join("\n"))];
  });
}

/**
 * Returns the groups in docs/reference/function-groups.md, in page order, each
 * with its tasks in their order: { group, tasks: [{ task, functions }] }. The
 * functions of a task are names, from A to Z, capitals first.
 */
export function groupTasks() {
  const files = functionFiles();
  const [, ...groups] = linesOf("function-groups.md").join("\n").split(/^##+ /m);
  return groups.map((text) => {
    const [group, ...lines] = text.split("\n");
    const tasks = lines.filter((line) => line.startsWith("- ")).map((line) => line.slice(2).trim());
    const functionsOf = (task) =>
      files
        .filter((row) => row.group === group && row.task === task)
        .map((row) => row.Name)
        .sort();
    return { group, tasks: tasks.map((task) => ({ task, functions: functionsOf(task) })) };
  });
}

/**
 * Returns the address of a group's overview. Until the site has one, it is the
 * heading of the group in the list of all functions.
 */
export function groupAddress(group) {
  const words = group.toLowerCase().match(/[a-z0-9]+/g);
  const overview = `reference/functions/${words.join("-")}/`;
  const heading = group
    .toLowerCase()
    .replace(/[^a-z0-9 ]/g, "")
    .replaceAll(" ", "-");
  return `/pcm-lang/${pageAddresses().includes(overview) ? overview : `reference/functions/#${heading}`}`;
}

/**
 * Returns the pieces of the text about all groups that the site shows, a
 * paragraph or an item of a list each: in function-groups.md, what stands between
 * the comment for the site and the first group.
 */
export function groupsIntro() {
  const [above] = linesOf("function-groups.md").join("\n").split(/^## /m);
  const [, text] = above.split(/^<!-- The docs site shows .* -->$/m);
  return text
    .split(/\n+/)
    .filter((line) => line)
    .map((line) => plainText(line.replace(/^- /, "")));
}

/** Returns what a reader sees of a piece of Markdown from these files. */
export function plainText(markdown) {
  return markdown
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/`/g, "")
    .replace(/\*\*(.*?):?\*\*/g, "$1") // the badge of a label drops its colon
    .replace(/\*([^*]+)\*/g, "$1")
    .replace(/\s+/g, " ")
    .trim();
}

/** Whether the row's name is no function: an operator word, or a block name such as for_next. Keywords and Control flow describe these. */
export function isStatementWord(row) {
  return ["Word operators", "Block names"].includes(row.group);
}

/** Whether a name has a page of its own: a function with a file. */
export function hasOwnPage(row) {
  return row.ownPage;
}
