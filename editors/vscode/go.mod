// The only Go code here is a program for the extension's tests, in
// test/support/stand-in/. The file makes this folder a module of its own, so
// that `go ./...` at the root skips it, with any Go files in node_modules.
module pcm-lang/editors/vscode

go 1.24.0
