// New words on a page for readers who never wrote code. A word in italics is
// new, and is explained where it stands.

/**
 * Returns the new words that a reader of an element meets before their
 * explanation. Scripts, output and quoted messages do not count, and neither
 * does the name of the language, or what stands in the elements named in
 * "alsoSkip", such as "A".
 */
export function usedTooEarly(element, alsoSkip = []) {
  const skip = ["PRE", "BLOCKQUOTE", ...alsoSkip];
  const early = [];
  let before = "";
  const walk = (node) => {
    if (skip.includes(node.nodeName)) {
      return;
    }
    if (node.nodeName === "EM" && new RegExp(`\\b${node.textContent}s?\\b`, "i").test(before)) {
      early.push(node.textContent);
    }
    if (node.nodeType === 3) {
      before += node.textContent.replace("Parameter Coded Measurement", "");
    } else {
      node.childNodes.forEach(walk);
    }
  };
  walk(element);
  return early;
}

/** Returns the words that an element explains. */
export function newWords(element) {
  return [...element.querySelectorAll("em")].map((word) => word.textContent);
}
