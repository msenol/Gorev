package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/msenol/gorev/internal/gorev"
	"github.com/msenol/gorev/internal/i18n"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeIDETools stands in for the detector and the installer the IDE tools work
// with: the test says what was detected, what the latest release is and what the
// installation and the uninstallation answer
type fakeIDETools struct {
	detected  map[gorev.IDEType]*gorev.IDEInfo
	detectErr error
	latest    *gorev.ExtensionInfo
	latestErr error
	// versions is the version of the extension each IDE has; an IDE missing from it
	// does not have the extension
	versions  map[gorev.IDEType]string
	install   func(ideType gorev.IDEType) (*gorev.InstallResult, error)
	uninstall func(ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error)

	latestCalls int
	installed   []gorev.IDEType // the IDEs the installation was asked for, in order
	uninstalled string          // the extension the uninstallation was asked for
	cleanups    int
}

func (f *fakeIDETools) DetectAllIDEs(ctx context.Context) (map[gorev.IDEType]*gorev.IDEInfo, error) {
	return f.detected, f.detectErr
}

func (f *fakeIDETools) GetExtensionVersion(ctx context.Context, ideType gorev.IDEType, extensionID string) (string, error) {
	if version, ok := f.versions[ideType]; ok {
		return version, nil
	}
	return "", errors.New(string(ideType) + " has not " + extensionID)
}

func (f *fakeIDETools) LatestExtensionInfo(ctx context.Context) (*gorev.ExtensionInfo, error) {
	f.latestCalls++
	return f.latest, f.latestErr
}

func (f *fakeIDETools) InstallExtension(ctx context.Context, ideType gorev.IDEType, extensionInfo *gorev.ExtensionInfo) (*gorev.InstallResult, error) {
	f.installed = append(f.installed, ideType)
	return f.install(ideType)
}

func (f *fakeIDETools) InstallToAllIDEs(ctx context.Context, extensionInfo *gorev.ExtensionInfo) ([]gorev.InstallResult, error) {
	var results []gorev.InstallResult
	for ideType := range f.detected {
		result, err := f.InstallExtension(ctx, ideType, extensionInfo)
		if result == nil {
			return nil, err
		}
		results = append(results, *result)
	}
	return results, nil
}

func (f *fakeIDETools) UninstallExtension(ctx context.Context, ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error) {
	f.uninstalled = extensionID
	return f.uninstall(ideType, extensionID)
}

func (f *fakeIDETools) Cleanup() error {
	f.cleanups++
	return nil
}

// installedResult is what the installer answers when an IDE took the package
func installedResult(ideType gorev.IDEType, extensionInfo *gorev.ExtensionInfo) *gorev.InstallResult {
	return &gorev.InstallResult{
		Success:   true,
		Extension: extensionInfo.ID,
		IDE:       string(ideType),
		Version:   extensionInfo.Version,
		Message:   "installed into " + string(ideType),
	}
}

// ideHandlers answers with handlers whose IDE tools are the fake
func ideHandlers(tools *fakeIDETools) *Handlers {
	return &Handlers{ideTools: tools}
}

// answered is what a tool answered: its text, and whether as an error
type answered struct {
	text    string
	isError bool
}

// bothLanguages calls the tool under each language and answers with the result of
// each call, the process language set to the one of the call
func bothLanguages(t *testing.T, call func() (*mcp.CallToolResult, error)) map[string]answered {
	t.Helper()

	answers := map[string]answered{}
	for _, lang := range []string{"en", "tr"} {
		t.Setenv(i18n.LanguageEnv, lang)
		result, err := call()
		require.NoError(t, err)
		require.NotNil(t, result)
		answers[lang] = answered{text: getResultText(result), isError: result.IsError}
	}
	return answers
}

// isAnswer pins the text of an answer and whether it is an error
func isAnswer(t *testing.T, got answered, want string, isError bool) {
	t.Helper()

	assert.Equal(t, want, got.text)
	assert.Equal(t, isError, got.isError, "an error result: %v", isError)
}

var (
	ideTypes        = strings.Join([]string{"vscode", "cursor", "windsurf"}, ", ")
	ideTypesWithAll = ideTypes + ", all"
)

func TestIDEDetect(t *testing.T) {
	t.Run("the IDEs of the machine", func(t *testing.T) {
		tools := &fakeIDETools{detected: map[gorev.IDEType]*gorev.IDEInfo{
			gorev.IDETypeVSCode: {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", ExecutablePath: "/usr/bin/code", ConfigPath: "/home/u/.config/Code/User", ExtensionsPath: "/home/u/.vscode/extensions", IsInstalled: true},
			gorev.IDETypeCursor: {Type: gorev.IDETypeCursor, Name: "Cursor", ExecutablePath: "/usr/bin/cursor", IsInstalled: true},
		}}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEDetect(map[string]interface{}{})
		})

		// The IDEs come in no fixed order: each is looked for on its own, under
		// the header
		assert.False(t, answers["en"].isError)
		assert.True(t, strings.HasPrefix(answers["en"].text, "# 🔍 Detected IDEs\n\n"), answers["en"].text)
		assert.Contains(t, answers["en"].text, "## 🔵 Visual Studio Code\n"+
			"- **IDE type:** vscode\n"+
			"- **Executable:** /usr/bin/code\n"+
			"- **Config path:** /home/u/.config/Code/User\n"+
			"- **Extensions path:** /home/u/.vscode/extensions\n\n")
		assert.Contains(t, answers["en"].text, "## 🖱️ Cursor\n"+
			"- **IDE type:** cursor\n"+
			"- **Executable:** /usr/bin/cursor\n\n")

		assert.False(t, answers["tr"].isError)
		assert.True(t, strings.HasPrefix(answers["tr"].text, "# 🔍 Algılanan IDE'ler\n\n"), answers["tr"].text)
		assert.Contains(t, answers["tr"].text, "## 🔵 Visual Studio Code\n"+
			"- **IDE türü:** vscode\n"+
			"- **Çalıştırılabilir dosya:** /usr/bin/code\n"+
			"- **Yapılandırma yolu:** /home/u/.config/Code/User\n"+
			"- **Extension yolu:** /home/u/.vscode/extensions\n\n")
		assert.Contains(t, answers["tr"].text, "## 🖱️ Cursor\n"+
			"- **IDE türü:** cursor\n"+
			"- **Çalıştırılabilir dosya:** /usr/bin/cursor\n\n")
	})

	t.Run("no IDE", func(t *testing.T) {
		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(&fakeIDETools{detected: map[gorev.IDEType]*gorev.IDEInfo{}}).IDEDetect(map[string]interface{}{})
		})

		isAnswer(t, answers["en"], "No IDEs detected yet.", false)
		isAnswer(t, answers["tr"], "Henüz IDE algılanamadı.", false)
	})

	t.Run("the detection fails", func(t *testing.T) {
		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(&fakeIDETools{detectErr: errors.New("boom")}).IDEDetect(map[string]interface{}{})
		})

		isAnswer(t, answers["en"], "IDE detection failed: boom", true)
		isAnswer(t, answers["tr"], "IDE algılaması başarısız: boom", true)
	})

	t.Run("without tools of its own, the machine answers", func(t *testing.T) {
		result, err := (&Handlers{}).IDEDetect(map[string]interface{}{})

		// Whatever the machine has, the answer is a text, never a failure of the tool
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.False(t, result.IsError)
		assert.NotEmpty(t, getResultText(result))
	})
}

func TestIDEInstallExtension(t *testing.T) {
	latest := &gorev.ExtensionInfo{ID: gorev.ExtensionID, Name: gorev.ExtensionName, Version: "1.2.3"}
	vscode := map[gorev.IDEType]*gorev.IDEInfo{gorev.IDETypeVSCode: {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", IsInstalled: true}}

	t.Run("the IDE is not named", func(t *testing.T) {
		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(&fakeIDETools{}).IDEInstallExtension(map[string]interface{}{})
		})

		isAnswer(t, answers["en"], "ide_type parameter is required. Valid values: "+ideTypesWithAll, true)
		isAnswer(t, answers["tr"], "ide_type parametresi gerekli. Geçerli değerler: "+ideTypesWithAll, true)
	})

	t.Run("the IDE named is none of them", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, latest: latest}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEInstallExtension(map[string]interface{}{"ide_type": "nope"})
		})

		isAnswer(t, answers["en"], "invalid value for field 'ide_type': 'nope'. Valid values: "+ideTypesWithAll, true)
		isAnswer(t, answers["tr"], "ide_type için geçersiz değer: 'nope'. Geçerli değerler: "+ideTypesWithAll, true)
		// Nothing was asked of GitHub for a name that is no IDE
		assert.Zero(t, tools.latestCalls)
	})

	t.Run("no IDE on the machine", func(t *testing.T) {
		tools := &fakeIDETools{detected: map[gorev.IDEType]*gorev.IDEInfo{}, latest: latest}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEInstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		isAnswer(t, answers["en"], "No IDEs detected yet.", false)
		isAnswer(t, answers["tr"], "Henüz IDE algılanamadı.", false)
		assert.Zero(t, tools.latestCalls, "nothing is asked of GitHub without an IDE")
	})

	t.Run("GitHub does not answer", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, latestErr: errors.New("no route to host")}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEInstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		isAnswer(t, answers["en"], "Failed to get the latest extension information: no route to host", true)
		isAnswer(t, answers["tr"], "En son extension bilgisi alınamadı: no route to host", true)
		assert.Equal(t, 2, tools.cleanups, "the downloads are cleaned up whatever happens")
	})

	t.Run("the IDE takes the package", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, latest: latest, install: func(ideType gorev.IDEType) (*gorev.InstallResult, error) {
			return installedResult(ideType, latest), nil
		}}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEInstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		isAnswer(t, answers["en"], "# 📦 Extension Installation Results\n\n"+
			"## ✅ vscode\n"+
			"- **Extension:** mehmetsenol.gorev-vscode\n"+
			"- **Version:** v1.2.3\n"+
			"- **Status:** installed into vscode\n\n"+
			"**Summary**: 1/1 installations successful\n", false)
		isAnswer(t, answers["tr"], "# 📦 Extension Kurulum Sonuçları\n\n"+
			"## ✅ vscode\n"+
			"- **Extension:** mehmetsenol.gorev-vscode\n"+
			"- **Sürüm:** v1.2.3\n"+
			"- **Durum:** installed into vscode\n\n"+
			"**Özet**: 1/1 kurulum başarılı\n", false)
		assert.Equal(t, []gorev.IDEType{gorev.IDETypeVSCode, gorev.IDETypeVSCode}, tools.installed, "the IDE named, once per language")
	})

	t.Run("the IDE refuses the package", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, latest: latest, install: func(ideType gorev.IDEType) (*gorev.InstallResult, error) {
			return &gorev.InstallResult{Extension: gorev.ExtensionID, IDE: string(ideType), Message: "the IDE said no"}, errors.New("the IDE said no")
		}}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEInstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		// A result is there to show: the failure is in it, the tool does not fail
		isAnswer(t, answers["en"], "# 📦 Extension Installation Results\n\n"+
			"## ❌ vscode\n"+
			"- **Extension:** mehmetsenol.gorev-vscode\n"+
			"- **Status:** the IDE said no\n\n"+
			"**Summary**: 0/1 installations successful\n", false)
		isAnswer(t, answers["tr"], "# 📦 Extension Kurulum Sonuçları\n\n"+
			"## ❌ vscode\n"+
			"- **Extension:** mehmetsenol.gorev-vscode\n"+
			"- **Durum:** the IDE said no\n\n"+
			"**Özet**: 0/1 kurulum başarılı\n", false)
	})

	t.Run("every IDE", func(t *testing.T) {
		tools := &fakeIDETools{
			detected: map[gorev.IDEType]*gorev.IDEInfo{
				gorev.IDETypeVSCode:   {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", IsInstalled: true},
				gorev.IDETypeWindsurf: {Type: gorev.IDETypeWindsurf, Name: "Windsurf", IsInstalled: true},
			},
			latest: latest,
			install: func(ideType gorev.IDEType) (*gorev.InstallResult, error) {
				if ideType == gorev.IDETypeWindsurf {
					return &gorev.InstallResult{Extension: gorev.ExtensionID, IDE: string(ideType), Message: "no room"}, errors.New("no room")
				}
				return installedResult(ideType, latest), nil
			},
		}

		t.Setenv(i18n.LanguageEnv, "en")
		result, err := ideHandlers(tools).IDEInstallExtension(map[string]interface{}{"ide_type": "all"})
		require.NoError(t, err)

		text := getResultText(result)
		assert.False(t, result.IsError)
		assert.Contains(t, text, "## ✅ vscode\n- **Extension:** mehmetsenol.gorev-vscode\n- **Version:** v1.2.3\n- **Status:** installed into vscode\n")
		assert.Contains(t, text, "## ❌ windsurf\n- **Extension:** mehmetsenol.gorev-vscode\n- **Status:** no room\n")
		assert.Contains(t, text, "**Summary**: 1/2 installations successful\n")
		assert.Len(t, tools.installed, 2)
	})
}

func TestIDEUpdateExtension(t *testing.T) {
	latest := &gorev.ExtensionInfo{ID: gorev.ExtensionID, Name: gorev.ExtensionName, Version: "1.2.3"}
	tools := &fakeIDETools{
		detected: map[gorev.IDEType]*gorev.IDEInfo{gorev.IDETypeVSCode: {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", IsInstalled: true}},
		latest:   latest,
		install: func(ideType gorev.IDEType) (*gorev.InstallResult, error) {
			return installedResult(ideType, latest), nil
		},
	}

	answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
		return ideHandlers(tools).IDEUpdateExtension(map[string]interface{}{"ide_type": "vscode"})
	})

	isAnswer(t, answers["en"], "# 🔄 Extension Update Results (v1.2.3)\n\n"+
		"## ✅ vscode\n"+
		"- **Extension:** mehmetsenol.gorev-vscode\n"+
		"- **Version:** v1.2.3\n"+
		"- **Status:** installed into vscode\n\n"+
		"**Summary**: 1/1 updates successful\n", false)
	isAnswer(t, answers["tr"], "# 🔄 Extension Güncelleme Sonuçları (v1.2.3)\n\n"+
		"## ✅ vscode\n"+
		"- **Extension:** mehmetsenol.gorev-vscode\n"+
		"- **Sürüm:** v1.2.3\n"+
		"- **Durum:** installed into vscode\n\n"+
		"**Özet**: 1/1 güncelleme başarılı\n", false)
}

func TestIDEUninstallExtension(t *testing.T) {
	vscode := map[gorev.IDEType]*gorev.IDEInfo{gorev.IDETypeVSCode: {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", IsInstalled: true}}

	t.Run("the IDE is not named", func(t *testing.T) {
		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(&fakeIDETools{}).IDEUninstallExtension(map[string]interface{}{})
		})

		// "all" is no IDE to remove an extension from
		isAnswer(t, answers["en"], "ide_type parameter is required. Valid values: "+ideTypes, true)
		isAnswer(t, answers["tr"], "ide_type parametresi gerekli. Geçerli değerler: "+ideTypes, true)
	})

	t.Run("all is no IDE to remove from", func(t *testing.T) {
		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(&fakeIDETools{}).IDEUninstallExtension(map[string]interface{}{"ide_type": "all"})
		})

		isAnswer(t, answers["en"], "invalid value for field 'ide_type': 'all'. Valid values: "+ideTypes, true)
		isAnswer(t, answers["tr"], "ide_type için geçersiz değer: 'all'. Geçerli değerler: "+ideTypes, true)
	})

	t.Run("the extension of Gorev is removed", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, uninstall: func(ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error) {
			return &gorev.InstallResult{Success: true, Extension: extensionID, IDE: string(ideType), Message: "removed from " + string(ideType)}, nil
		}}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEUninstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		isAnswer(t, answers["en"], "# 🗑️ Extension Uninstallation Result\n\n"+
			"## ✅ vscode\n"+
			"- **Extension:** mehmetsenol.gorev-vscode\n"+
			"- **Status:** removed from vscode\n\n", false)
		isAnswer(t, answers["tr"], "# 🗑️ Extension Kaldırma Sonucu\n\n"+
			"## ✅ vscode\n"+
			"- **Extension:** mehmetsenol.gorev-vscode\n"+
			"- **Durum:** removed from vscode\n\n", false)
		assert.Equal(t, gorev.ExtensionID, tools.uninstalled, "the extension of Gorev, as none was named")
	})

	t.Run("another extension is named", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, uninstall: func(ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error) {
			return &gorev.InstallResult{Success: true, Extension: extensionID, IDE: string(ideType)}, nil
		}}

		_, err := ideHandlers(tools).IDEUninstallExtension(map[string]interface{}{"ide_type": "vscode", "extension_id": "someone.other"})
		require.NoError(t, err)

		assert.Equal(t, "someone.other", tools.uninstalled)
	})

	t.Run("the IDE does not have it", func(t *testing.T) {
		tools := &fakeIDETools{detected: vscode, uninstall: func(ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error) {
			return &gorev.InstallResult{Extension: extensionID, IDE: string(ideType), Message: "not there"}, errors.New("not there")
		}}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEUninstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		isAnswer(t, answers["en"], "not there", true)
		isAnswer(t, answers["tr"], "not there", true)
	})

	t.Run("the detection fails", func(t *testing.T) {
		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(&fakeIDETools{detectErr: errors.New("boom")}).IDEUninstallExtension(map[string]interface{}{"ide_type": "vscode"})
		})

		isAnswer(t, answers["en"], "IDE detection failed: boom", true)
		isAnswer(t, answers["tr"], "IDE algılaması başarısız: boom", true)
	})
}

func TestIDEExtensionStatus(t *testing.T) {
	latest := &gorev.ExtensionInfo{ID: gorev.ExtensionID, Version: "1.2.3"}
	// VS Code is up to date, Cursor is behind, Windsurf has nothing
	detected := map[gorev.IDEType]*gorev.IDEInfo{
		gorev.IDETypeVSCode:   {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", IsInstalled: true},
		gorev.IDETypeWindsurf: {Type: gorev.IDETypeWindsurf, Name: "Windsurf", IsInstalled: true},
		gorev.IDETypeCursor:   {Type: gorev.IDETypeCursor, Name: "Cursor", IsInstalled: true},
	}
	versions := map[gorev.IDEType]string{gorev.IDETypeVSCode: "1.2.3", gorev.IDETypeCursor: "1.0.0"}

	t.Run("every IDE with its version", func(t *testing.T) {
		tools := &fakeIDETools{detected: detected, versions: versions, latest: latest}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEExtensionStatus(map[string]interface{}{})
		})

		// The IDEs come in no fixed order: each is looked for on its own
		assert.False(t, answers["en"].isError)
		assert.True(t, strings.HasPrefix(answers["en"].text, "# 📊 Extension Status Report\n\n**Latest Available Version**: v1.2.3\n\n"), answers["en"].text)
		assert.Contains(t, answers["en"].text, "## 🔵 Visual Studio Code\n- **Status:** ✅ Installed v1.2.3\n\n")
		assert.Contains(t, answers["en"].text, "## 🖱️ Cursor\n- **Status:** ⚠️ Installed v1.0.0, update available: v1.2.3\n\n")
		assert.Contains(t, answers["en"].text, "## 🌊 Windsurf\n- **Status:** ❌ windsurf has not mehmetsenol.gorev-vscode\n\n")
		assert.Equal(t, 5, strings.Count(answers["en"].text, "\n\n"), "the header, the latest version and the three IDEs")

		assert.False(t, answers["tr"].isError)
		assert.True(t, strings.HasPrefix(answers["tr"].text, "# 📊 Extension Durum Raporu\n\n**Son kullanılabilir sürüm**: v1.2.3\n\n"), answers["tr"].text)
		assert.Contains(t, answers["tr"].text, "## 🔵 Visual Studio Code\n- **Durum:** ✅ Kurulu v1.2.3\n\n")
		assert.Contains(t, answers["tr"].text, "## 🖱️ Cursor\n- **Durum:** ⚠️ Kurulu v1.0.0, güncelleme var: v1.2.3\n\n")
		assert.Contains(t, answers["tr"].text, "## 🌊 Windsurf\n- **Durum:** ❌ windsurf has not mehmetsenol.gorev-vscode\n\n")
	})

	t.Run("without GitHub the report goes on", func(t *testing.T) {
		tools := &fakeIDETools{detected: detected, versions: versions, latestErr: errors.New("offline")}

		t.Setenv(i18n.LanguageEnv, "en")
		result, err := ideHandlers(tools).IDEExtensionStatus(map[string]interface{}{})
		require.NoError(t, err)

		text := getResultText(result)
		assert.False(t, result.IsError)
		assert.True(t, strings.HasPrefix(text, "# 📊 Extension Status Report\n\n## "), "no line on the latest version")
		// Without the latest version nothing is known to be behind
		assert.Contains(t, text, "## 🖱️ Cursor\n- **Status:** ✅ Installed v1.0.0\n\n")
	})

	t.Run("no IDE on the machine", func(t *testing.T) {
		tools := &fakeIDETools{detected: map[gorev.IDEType]*gorev.IDEInfo{}, latest: latest}

		answers := bothLanguages(t, func() (*mcp.CallToolResult, error) {
			return ideHandlers(tools).IDEExtensionStatus(map[string]interface{}{})
		})

		isAnswer(t, answers["en"], "No IDEs detected yet.", false)
		isAnswer(t, answers["tr"], "Henüz IDE algılanamadı.", false)
	})
}

// TestIDEManageRoutesTheActions pins that each action of gorev_ide reaches its tool
func TestIDEManageRoutesTheActions(t *testing.T) {
	latest := &gorev.ExtensionInfo{ID: gorev.ExtensionID, Version: "1.2.3"}
	tools := &fakeIDETools{
		detected: map[gorev.IDEType]*gorev.IDEInfo{gorev.IDETypeVSCode: {Type: gorev.IDETypeVSCode, Name: "Visual Studio Code", IsInstalled: true}},
		latest:   latest,
		install: func(ideType gorev.IDEType) (*gorev.InstallResult, error) {
			return installedResult(ideType, latest), nil
		},
		uninstall: func(ideType gorev.IDEType, extensionID string) (*gorev.InstallResult, error) {
			return installedResult(ideType, latest), nil
		},
	}
	h := ideHandlers(tools)
	t.Setenv(i18n.LanguageEnv, "en")

	result, err := h.IDEManage(map[string]interface{}{"action": "detect"})
	require.NoError(t, err)
	assert.Contains(t, getResultText(result), "Detected IDEs")

	result, err = h.IDEManage(map[string]interface{}{"action": "install", "ide_type": "vscode"})
	require.NoError(t, err)
	assert.Contains(t, getResultText(result), "Extension Installation Results")
	assert.Equal(t, []gorev.IDEType{gorev.IDETypeVSCode}, tools.installed)

	result, err = h.IDEManage(map[string]interface{}{"action": "uninstall", "ide_type": "vscode"})
	require.NoError(t, err)
	assert.Contains(t, getResultText(result), "Extension Uninstallation Result")
	assert.Equal(t, gorev.ExtensionID, tools.uninstalled)

	result, err = h.IDEManage(map[string]interface{}{"action": "status"})
	require.NoError(t, err)
	assert.Contains(t, getResultText(result), "Extension Status Report")

	result, err = h.IDEManage(map[string]interface{}{"action": "update", "ide_type": "vscode"})
	require.NoError(t, err)
	assert.Contains(t, getResultText(result), "Extension Update Results")
	assert.Equal(t, []gorev.IDEType{gorev.IDETypeVSCode, gorev.IDETypeVSCode}, tools.installed)
}

// BenchmarkIDEDetect measures the detection on the machine the benchmark runs on
func BenchmarkIDEDetect(b *testing.B) {
	handlers := &Handlers{}
	params := map[string]interface{}{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := handlers.IDEDetect(params); err != nil {
			b.Fatalf("IDEDetect should not error: %v", err)
		}
	}
}
