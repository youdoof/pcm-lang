/**
 * Returns the file of an address of the site, which file:// needs: that of a
 * folder is its index.html. The address has no slash at its start, and the
 * #section stays.
 * @param {string} address
 */
export function fileOf(address) {
  return address.replace(/^(|[^#]*\/)(?=#|$)/, "$1index.html");
}
