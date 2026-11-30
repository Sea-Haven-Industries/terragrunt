package util

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"sort"
	"testing"

	"fmt"

	"github.com/gruntwork-io/terragrunt/test/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPathRelativeTo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path     string
		basePath string
		expected string
	}{
		{"", "", "."},
		{helpers.RootFolder, helpers.RootFolder, "."},
		{helpers.RootFolder, helpers.RootFolder + "child", ".."},
		{helpers.RootFolder, helpers.RootFolder + "child/sub-child/sub-sub-child", "../../.."},
		{helpers.RootFolder + "other-child", helpers.RootFolder + "child", "../other-child"},
		{helpers.RootFolder + "other-child/sub-child", helpers.RootFolder + "child/sub-child", "../../other-child/sub-child"},
		{helpers.RootFolder + "root", helpers.RootFolder + "other-root", "../root"},
		{helpers.RootFolder + "root", helpers.RootFolder + "other-root/sub-child/sub-sub-child", "../../../root"},
	}

	for _, testCase := range testCases {
		actual, err := GetPathRelativeTo(testCase.path, testCase.basePath)
		assert.Nil(t, err, "Unexpected error for path %s and basePath %s: %v", testCase.path, testCase.basePath, err)
		assert.Equal(t, testCase.expected, actual, "For path %s and basePath %s", testCase.path, testCase.basePath)
	}
}

func TestCanonicalPath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path     string
		basePath string
		expected string
	}{
		{"", helpers.RootFolder + "foo", helpers.RootFolder + "foo"},
		{".", helpers.RootFolder + "foo", helpers.RootFolder + "foo"},
		{"bar", helpers.RootFolder + "foo", helpers.RootFolder + "foo/bar"},
		{"bar/baz/blah", helpers.RootFolder + "foo", helpers.RootFolder + "foo/bar/baz/blah"},
		{"bar/../blah", helpers.RootFolder + "foo", helpers.RootFolder + "foo/blah"},
		{"bar/../..", helpers.RootFolder + "foo", helpers.RootFolder},
		{"bar/.././../baz", helpers.RootFolder + "foo", helpers.RootFolder + "baz"},
		{"bar", helpers.RootFolder + "foo/../baz", helpers.RootFolder + "baz/bar"},
		{"a/b/../c/d/..", helpers.RootFolder + "foo/../baz/.", helpers.RootFolder + "baz/a/c"},
		{helpers.RootFolder + "other", helpers.RootFolder + "foo", helpers.RootFolder + "other"},
		{helpers.RootFolder + "other/bar/blah", helpers.RootFolder + "foo", helpers.RootFolder + "other/bar/blah"},
		{helpers.RootFolder + "other/../blah", helpers.RootFolder + "foo", helpers.RootFolder + "blah"},
	}

	for _, testCase := range testCases {
		actual, err := CanonicalPath(testCase.path, testCase.basePath)
		assert.Nil(t, err, "Unexpected error for path %s and basePath %s: %v", testCase.path, testCase.basePath, err)
		assert.Equal(t, testCase.expected, actual, "For path %s and basePath %s", testCase.path, testCase.basePath)
	}
}

func TestGlobCanonicalPath(t *testing.T) {
	t.Parallel()

	basePath := "testdata/fixture-glob-canonical"

	expectedHelper := func(path string) string {
		basePath, err := filepath.Abs(basePath)
		assert.NoError(t, err)
		return filepath.Join(basePath, path)
	}

	testCases := []struct {
		paths    []string
		expected []string
	}{
		{[]string{"module-a", "module-b/module-b-child/.."}, []string{expectedHelper("module-a"), expectedHelper("module-b")}},
		{[]string{"*-a", "*-b"}, []string{expectedHelper("module-a"), expectedHelper("module-b")}},
		{[]string{"module-*"}, []string{expectedHelper("module-a"), expectedHelper("module-b")}},
		{[]string{"module-*/*.hcl"}, []string{expectedHelper("module-a/terragrunt.hcl"), expectedHelper("module-b/terragrunt.hcl")}},
		{[]string{"module-*/**/*.hcl"}, []string{expectedHelper("module-a/terragrunt.hcl"), expectedHelper("module-b/terragrunt.hcl"), expectedHelper("module-b/module-b-child/terragrunt.hcl")}},
	}

	for _, testCase := range testCases {
		actual, err := GlobCanonicalPath(basePath, testCase.paths...)

		sort.Slice(actual, func(i, j int) bool {
			return actual[i] < actual[j]
		})

		sort.Slice(testCase.expected, func(i, j int) bool {
			return testCase.expected[i] < testCase.expected[j]
		})

		assert.Nil(t, err, "Unexpected error for paths %s and basePath %s: %v", testCase.paths, basePath, err)
		assert.Equal(t, testCase.expected, actual, "For path %s and basePath %s", testCase.paths, basePath)
	}
}

func TestPathContainsHiddenFileOrFolder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path     string
		expected bool
	}{
		{"", false},
		{".", false},
		{".foo", true},
		{".foo/", true},
		{"foo/bar", false},
		{"/foo/bar", false},
		{".foo/bar", true},
		{"foo/.bar", true},
		{"/foo/.bar", true},
		{"/foo/./bar", false},
		{"/foo/../bar", false},
		{"/foo/.././bar", false},
		{"/foo/.././.bar", true},
		{"/foo/.././.bar/", true},
	}

	for _, testCase := range testCases {
		path := filepath.FromSlash(testCase.path)
		actual := TerragruntExcludes(path)
		assert.Equal(t, testCase.expected, actual, "For path %s", path)
	}
}

func TestJoinTerraformModulePath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		modulesFolder string
		path          string
		expected      string
	}{
		{"foo", "bar", "foo//bar"},
		{"foo/", "bar", "foo//bar"},
		{"foo", "/bar", "foo//bar"},
		{"foo/", "/bar", "foo//bar"},
		{"foo//", "/bar", "foo//bar"},
		{"foo//", "//bar", "foo//bar"},
		{"/foo/bar/baz", "/a/b/c", "/foo/bar/baz//a/b/c"},
		{"/foo/bar/baz/", "//a/b/c", "/foo/bar/baz//a/b/c"},
		{"/foo?ref=feature/1", "bar", "/foo//bar?ref=feature/1"},
		{"/foo?ref=feature/1", "/bar", "/foo//bar?ref=feature/1"},
		{"/foo//?ref=feature/1", "/bar", "/foo//bar?ref=feature/1"},
		{"/foo//?ref=feature/1", "//bar", "/foo//bar?ref=feature/1"},
		{"/foo/bar/baz?ref=feature/1", "/a/b/c", "/foo/bar/baz//a/b/c?ref=feature/1"},
		{"/foo/bar/baz/?ref=feature/1", "//a/b/c", "/foo/bar/baz//a/b/c?ref=feature/1"},
	}

	for _, testCase := range testCases {
		t.Run(fmt.Sprintf("%s-%s", testCase.modulesFolder, testCase.path), func(t *testing.T) {
			actual := JoinTerraformModulePath(testCase.modulesFolder, testCase.path)
			assert.Equal(t, testCase.expected, actual)
		})
	}
}

func TestFileManifest(t *testing.T) {
	t.Parallel()

	var testfiles []string

	// create temp dir
	dir, err := os.MkdirTemp("", ".terragrunt-test-dir")
	require.NoError(t, err)
	for _, file := range []string{"file1", "file2"} {
		// create temp files in the dir
		f, err := os.CreateTemp(dir, file)
		assert.NoError(t, err, f.Close())
		testfiles = append(testfiles, f.Name())
	}
	// will later test if the file already doesn't exist
	testfiles = append(testfiles, path.Join(dir, "ephemeral-file-that-doesnt-exist.txt"))

	// create a manifest
	manifest := newFileManifest(dir, ".terragrunt-test-manifest")
	require.Nil(t, manifest.Create())
	// check the file manifest has been created
	require.FileExists(t, filepath.Join(manifest.ManifestFolder, manifest.ManifestFile))
	for _, file := range testfiles {
		assert.NoError(t, manifest.AddFile(file))
	}
	// check for a non-existent directory as well
	assert.NoError(t, manifest.AddDirectory(path.Join(dir, "ephemeral-directory-that-doesnt-exist")))

	require.NoError(t, manifest.Clean())
	// test if the files have been deleted
	for _, file := range testfiles {
		assert.Equal(t, FileExists(file), false)
	}

}

func TestSplitPath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path     string
		expected []string
	}{
		{"foo/bar/.tf/tg.hcl", []string{"foo", "bar", ".tf", "tg.hcl"}},
		{"/foo/bar/.tf/tg.hcl", []string{"", "foo", "bar", ".tf", "tg.hcl"}},
		{"../foo/bar/.tf/tg.hcl", []string{"..", "foo", "bar", ".tf", "tg.hcl"}},
		{"foo//////bar/.tf/tg.hcl", []string{"foo", "bar", ".tf", "tg.hcl"}},
	}

	for _, testCase := range testCases {
		actual := SplitPath(testCase.path)
		assert.Equal(t, testCase.expected, actual, "For path %s", testCase.path)
	}
}

func TestContainsPath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path     string
		subpath  string
		expected bool
	}{
		{"", "", true},
		{"/", "/", true},
		{"foo/bar/.tf/tg.hcl", "foo/bar", true},
		{"/foo/bar/.tf/tg.hcl", "foo/bar", true},
		{"foo/bar/.tf/tg.hcl", "bar", true},
		{"foo/bar/.tf/tg.hcl", ".tf/tg.hcl", true},
		{"foo/bar/.tf/tg.hcl", "tg.hcl", true},

		{"foo/bar/.tf/tg.hcl", "/bar", false},
		{"/foo/bar/.tf/tg.hcl", "/bar", false},
		{"foo/bar", "foo/bar/gee", false},
		{"foo/bar/.tf/tg.hcl", "foo/barf", false},
		{"foo/bar/.tf/tg.hcl", "foo/ba", false},
	}

	for _, testCase := range testCases {
		actual := ContainsPath(testCase.path, testCase.subpath)
		assert.Equal(t, testCase.expected, actual, "For path %s and subpath %s", testCase.path, testCase.subpath)
	}
}

func TestHasPathPrefix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		path     string
		prefix   string
		expected bool
	}{
		{"", "", true},
		{"/", "/", true},
		{"foo/bar/.tf/tg.hcl", "foo", true},
		{"/foo/bar/.tf/tg.hcl", "/foo", true},
		{"foo/bar/.tf/tg.hcl", "foo/bar", true},
		{"/foo/bar/.tf/tg.hcl", "/foo/bar", true},

		{"/", "", false},
		{"foo", "foo/bar/.tf/tg.hcl", false},
		{"/foo/bar/.tf/tg.hcl", "foo", false},
		{"/foo/bar/.tf/tg.hcl", "bar/.tf", false},
		{"/foo/bar/.tf/tg.hcl", "/foo/barf", false},
		{"/foo/bar/.tf/tg.hcl", "/foo/ba", false},
	}

	for _, testCase := range testCases {
		actual := HasPathPrefix(testCase.path, testCase.prefix)
		assert.Equal(t, testCase.expected, actual, "For path %s and prefix %s", testCase.path, testCase.prefix)
	}
}

func TestIncludeInCopy(t *testing.T) {
	includeInCopy := []string{"_module/.region2", "**/app2", "**/.include-me-too"}

	testCases := []struct {
		path         string
		copyExpected bool
	}{
		{"/app/terragrunt.hcl", true},
		{"/_module/main.tf", true},
		{"/_module/.region1/info.txt", false},
		{"/_module/.region3/project3-1/f1-2-levels.txt", false},
		{"/_module/.region3/project3-1/app1/.include-me-too/file.txt", true},
		{"/_module/.region3/project3-2/.f0/f0-3-levels.txt", false},
		{"/_module/.region2/.project2-1/app2/f2-dot-f2.txt", true},
		{"/_module/.region2/.project2-1/readme.txt", true},
		{"/_module/.region2/project2-2/f2-dot-f0.txt", true},
	}

	tempDir := t.TempDir()
	source := filepath.Join(tempDir, "source")
	destination := filepath.Join(tempDir, "destination")

	fileContent := []byte("source file")
	for _, testCase := range testCases {
		path := filepath.Join(source, testCase.path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), os.ModePerm))
		require.NoError(t, os.WriteFile(path, fileContent, 0644))
	}

	require.NoError(t, CopyFolderContents(source, destination, ".terragrunt-test", includeInCopy))

	for _, testCase := range testCases {
		_, err := os.Stat(filepath.Join(destination, testCase.path))
		assert.True(t,
			testCase.copyExpected && err == nil ||
				!testCase.copyExpected && errors.Is(err, os.ErrNotExist),
			"Unexpected copy result for file '%s' (should be copied: '%t') - got error: %s", testCase.path, testCase.copyExpected, err)
	}
}

// TestFileManifestCleanStaysInsideManifestFolder covers CVE-2026-45099 / GHSA-8394-6f8r-whxg: a manifest shipped
// in a downloaded module must not make Clean remove files outside the manifest folder.
func TestFileManifestCleanStaysInsideManifestFolder(t *testing.T) {
	t.Parallel()

	const manifestFile = ".terragrunt-module-manifest"

	base := t.TempDir()
	root := filepath.Join(base, "module")
	outside := filepath.Join(base, "outside")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "sub"), 0o700))
	require.NoError(t, os.MkdirAll(outside, 0o700))

	writeFile := func(p string) string {
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o600))
		return p
	}

	victimAbs := writeFile(filepath.Join(outside, "victim-abs"))
	victimTraversal := writeFile(filepath.Join(outside, "victim-traversal"))
	victimNested := writeFile(filepath.Join(outside, "victim-nested"))
	victimSymlink := writeFile(filepath.Join(outside, "victim-symlink"))
	inside := writeFile(filepath.Join(root, "inside"))
	insideSub := writeFile(filepath.Join(root, "sub", "inside-sub"))

	// root/link -> outside, so root/link/victim-symlink names a file outside root.
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))

	// A manifest outside root, referenced by a directory entry. It must not be read.
	outsideManifest := newFileManifest(outside, manifestFile)
	require.NoError(t, outsideManifest.Create())
	require.NoError(t, outsideManifest.AddFile(victimNested))
	require.NoError(t, outsideManifest.Close())

	// Nested manifest inside root that points back at itself and at root (cycles).
	subManifest := newFileManifest(filepath.Join(root, "sub"), manifestFile)
	require.NoError(t, subManifest.Create())
	require.NoError(t, subManifest.AddFile(insideSub))
	require.NoError(t, subManifest.AddDirectory(filepath.Join(root, "sub")))
	require.NoError(t, subManifest.AddDirectory(root))
	require.NoError(t, subManifest.Close())

	manifest := newFileManifest(root, manifestFile)
	require.NoError(t, manifest.Create())
	require.NoError(t, manifest.AddFile(victimAbs))
	require.NoError(t, manifest.AddFile(filepath.Join(root, "..", "outside", "victim-traversal")))
	require.NoError(t, manifest.AddFile(filepath.Join(root, "link", "victim-symlink")))
	require.NoError(t, manifest.AddFile(root))
	require.NoError(t, manifest.AddFile(inside))
	require.NoError(t, manifest.AddDirectory(outside))
	require.NoError(t, manifest.AddDirectory(filepath.Join(root, "sub")))
	require.NoError(t, manifest.Close())

	require.NoError(t, manifest.Clean())

	for _, p := range []string{victimAbs, victimTraversal, victimNested, victimSymlink} {
		assert.FileExists(t, p, "file outside the manifest folder was removed")
	}
	assert.FileExists(t, filepath.Join(outside, manifestFile), "manifest outside the manifest folder was removed")
	assert.DirExists(t, root)

	for _, p := range []string{inside, insideSub, filepath.Join(root, manifestFile), filepath.Join(root, "sub", manifestFile)} {
		assert.NoFileExists(t, p)
	}
}

func TestFileManifestCleanRejectsManifestFileOutsideFolder(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	root := filepath.Join(base, "module")
	require.NoError(t, os.MkdirAll(root, 0o700))

	manifest := newFileManifest(root, filepath.Join("..", "evil-manifest"))
	require.Error(t, manifest.Clean())
}

func TestRelPathInsideRoot(t *testing.T) {
	t.Parallel()

	root := filepath.Join(string(filepath.Separator), "work", "module")

	testCases := []struct {
		target string
		rel    string
		ok     bool
	}{
		{filepath.Join(root, "main.tf"), "main.tf", true},
		{filepath.Join(root, "a", "b.tf"), filepath.Join("a", "b.tf"), true},
		{root, "", false},
		{filepath.Join(root, ".."), "", false},
		{filepath.Join(root, "..", "other", "x"), "", false},
		{filepath.Join(string(filepath.Separator), "etc", "passwd"), "", false},
		{filepath.Join(string(filepath.Separator), "work", "module-sibling", "x"), "", false},
		{"", "", false},
	}

	for _, tc := range testCases {
		rel, ok := relPathInsideRoot(root, tc.target)
		assert.Equal(t, tc.ok, ok, tc.target)
		assert.Equal(t, tc.rel, rel, tc.target)
	}
}

func TestFileManifestCleanKeepsManifestWhenPassFails(t *testing.T) {
	t.Parallel()

	const manifestFile = ".terragrunt-module-manifest"

	root := t.TempDir()
	recorded := filepath.Join(root, "recorded")
	require.NoError(t, os.WriteFile(recorded, []byte("x"), 0o600))

	manifest := newFileManifest(root, manifestFile)
	require.NoError(t, manifest.Create())
	require.NoError(t, manifest.AddFile(recorded))
	require.NoError(t, manifest.Close())

	// Append bytes that are not a gob entry, as a run that crashed mid-write could leave.
	manifestPath := filepath.Join(root, manifestFile)
	f, err := os.OpenFile(manifestPath, os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = f.Write([]byte{0x07, 0xff, 0x01, 0x02})
	require.NoError(t, err)
	require.NoError(t, f.Close())

	require.Error(t, manifest.Clean())
	assert.FileExists(t, manifestPath, "manifest removed after a failed pass")
}

func TestFileManifestCleanKeepsAncestorManifestsWhenNestedPassFails(t *testing.T) {
	t.Parallel()

	const manifestFile = ".terragrunt-module-manifest"

	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	require.NoError(t, os.MkdirAll(sub, 0o700))

	subManifest := newFileManifest(sub, manifestFile)
	require.NoError(t, subManifest.Create())
	require.NoError(t, subManifest.Close())
	// A nested manifest that is not valid gob makes its pass fail.
	require.NoError(t, os.WriteFile(filepath.Join(sub, manifestFile), []byte{0x07, 0xff, 0x01, 0x02}, 0o600))

	manifest := newFileManifest(root, manifestFile)
	require.NoError(t, manifest.Create())
	require.NoError(t, manifest.AddDirectory(sub))
	require.NoError(t, manifest.Close())

	require.Error(t, manifest.Clean())
	assert.FileExists(t, filepath.Join(root, manifestFile), "root manifest removed although a nested pass failed")
	assert.FileExists(t, filepath.Join(sub, manifestFile))
}
