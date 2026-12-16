// This file is here to make Go leave this folder alone. The interface's packages are installed under it, in
// node_modules, and some of them carry Go files of their own, which go vet, go test, golangci-lint and govulncheck would
// otherwise take for part of Activate. A folder with a go.mod is a module of its own, and is not part of the one above
// it. Nothing else is in this module, and nothing imports it.
module activate.invalid/frontend

go 1.27.5
