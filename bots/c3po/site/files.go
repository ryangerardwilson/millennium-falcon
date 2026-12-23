package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
)

var assetVersion = func() string {
	sum := sha256.New()
	sum.Write(siteCSS)
	sum.Write(siteJS)
	return hex.EncodeToString(sum.Sum(nil)[:4])
}()

func assetPath(name string) string {
	return "/static/" + name + "?v=" + assetVersion
}

//go:embed web/site.css
var siteCSS []byte

//go:embed web/site.js
var siteJS []byte

//go:embed web/templates.html
var templatesHTML string
