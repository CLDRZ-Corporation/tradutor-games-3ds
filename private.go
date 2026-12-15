//go:build bundle

package main

import _ "embed"

//go:embed ptbr.json
var manifest []byte

func init() { embedded = manifest }
