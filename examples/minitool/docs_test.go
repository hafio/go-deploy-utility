package main

import (
	"testing"

	"github.com/hafio/go-deploy-utility/cataloguetest"
	"github.com/hafio/go-deploy-utility/notice"
	"github.com/hafio/go-deploy-utility/notice/noticetest"
)

// TestDocsCarryTheSupportNotice holds README.md and every docs/*.md to the notice directly
// under the H1, as a tool built on the module does.
func TestDocsCarryTheSupportNotice(t *testing.T) {
	noticetest.AssertDocs(t, notice.Must("minitool", "tool"), ".", noticetest.Options{})
}

// TestCatalogueMatchesTheTests holds docs/test.md to the test functions of this tree.
func TestCatalogueMatchesTheTests(t *testing.T) {
	cataloguetest.Assert(t, ".", cataloguetest.Options{})
}
