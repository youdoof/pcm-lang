// The offline copy under test. tools/release/offline-copy.sh extracts the zip and
// names the folder and the version.

/** @param {string} name */
function setting(name) {
  const value = process.env[name];
  if (!value) {
    throw new Error(`${name} is not set: run \`make offline-copy\`, which builds the copy and tests it`);
  }
  return value;
}

/** The folder of the extracted copy. */
export const copyDir = setting("OFFLINE_COPY");

/** The version it must show. */
export const version = setting("OFFLINE_VERSION");
