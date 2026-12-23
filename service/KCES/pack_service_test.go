package KCES

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MeidoPromotionAssociation/MeidoSerialization/v2/internal/kcesfixtures"
	serializationKCES "github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES"
	"github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES/aba"
	"github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES/ct"
)

func TestPackServicePackToAbaAndCtUsesPureDirectoryContract(t *testing.T) {
	parent := t.TempDir()
	input := filepath.Join(parent, "input")
	if err := os.MkdirAll(filepath.Join(input, "TextAsset"), 0755); err != nil {
		t.Fatal(err)
	}
	assetRelPath := filepath.Join("TextAsset", "sample.menuassets")
	if err := os.WriteFile(filepath.Join(input, assetRelPath), []byte("payload"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := (&PackService{}).PackToAbaAndCt(input, "pure_pack"); err != nil {
		t.Fatal(err)
	}
	bundle, af := readPackedAbaForTest(t, filepath.Join(parent, "pure_pack.aba"))
	if bundle.Header.Version != defaultKCESAbaVersion || bundle.Header.EngineVersion != defaultKCESUnityVersion || bundle.Header.GenerationVersion != defaultKCESGenerationVersion {
		t.Fatalf("UnityFS contract = version %d generation %q engine %q", bundle.Header.Version, bundle.Header.GenerationVersion, bundle.Header.EngineVersion)
	}
	if len(bundle.BlockInfo.DirectoryInfos) != 1 || !bundle.BlockInfo.DirectoryInfos[0].IsSerialized() {
		t.Fatalf("ABA directory = %+v", bundle.BlockInfo.DirectoryInfos)
	}
	if af.Header.Version != supportedSerializedFileVersion || af.Metadata.UnityVersion != defaultKCESUnityVersion || af.Metadata.TargetPlatform != defaultKCESTargetPlatform {
		t.Fatalf("SerializedFile contract = version %d Unity %q platform %d", af.Header.Version, af.Metadata.UnityVersion, af.Metadata.TargetPlatform)
	}
	wantIDs, err := buildCanonicalPathIDs([]string{filepath.ToSlash(assetRelPath)})
	if err != nil {
		t.Fatal(err)
	}
	wantID := wantIDs[strings.ToLower(filepath.ToSlash(assetRelPath))]
	var textInfo *aba.AssetInfo
	for infoIndex := range af.Metadata.AssetInfos {
		if af.Metadata.AssetInfos[infoIndex].TypeId == aba.ClassIDTextAsset {
			textInfo = &af.Metadata.AssetInfos[infoIndex]
		}
	}
	if textInfo == nil || textInfo.PathId != wantID {
		t.Fatalf("TextAsset info = %+v, want canonical PathID %d", textInfo, wantID)
	}
	container, err := af.GetAssetBundleContainerMap()
	if err != nil {
		t.Fatal(err)
	}
	if container[wantID] != "sample.menuassets" {
		t.Fatalf("m_Container[%d] = %q", wantID, container[wantID])
	}

	catalogFile, err := os.Open(filepath.Join(parent, "pure_pack.ct"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := ct.ReadContentTable(catalogFile)
	catalogFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := ct.DecodeCatalogFromCt(table)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Items) != 1 || testStringValue(catalog.Items[0].Name) != "sample.menuassets" {
		t.Fatalf("catalog items = %+v", catalog.Items)
	}
}

func TestPackServiceRejectsExternalStreamFiles(t *testing.T) {
	parent := t.TempDir()
	input := filepath.Join(parent, "input")
	if err := os.Mkdir(input, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(input, "sample.menuassets"), []byte("payload"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"CAB-generated.resS", "voice.resource", "data.resources"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(input, name)
			if err := os.WriteFile(path, []byte("external stream"), 0644); err != nil {
				t.Fatal(err)
			}
			err := (&PackService{}).PackToAbaAndCt(input, "stream_rejected")
			if err == nil || !strings.Contains(err.Error(), "stream payloads must be inlined") {
				t.Fatalf("PackToAbaAndCt error = %v", err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			assertPackPairAbsent(t, parent, "stream_rejected")
		})
	}
}

func TestCanonicalUnityObjectNames(t *testing.T) {
	for _, test := range []struct {
		classID    int32
		name, path string
	}{
		{aba.ClassIDTextAsset, "dress.menuassets", "TextAsset/dress.menuassets"},
		{aba.ClassIDTextAsset, "dress.materialassets", "TextAsset/dress.materialassets"},
		{aba.ClassIDTextAsset, "dress.model", "TextAsset/dress.model"},
		{aba.ClassIDTextAsset, "maid_collider.bytes", "TextAsset/maid_collider.bytes"},
		{aba.ClassIDTextAsset, "ik_collider.ikcol.bytes", "TextAsset/ik_collider.ikcol.bytes"},
		{aba.ClassIDTexture2D, "dress.TEX", "Texture2D/dress.TEX"},
		{aba.ClassIDTexture2D, "atlas.01", "Texture2D/atlas.01.texture2d.mskces"},
		{aba.ClassIDSprite, "icon.tex", "Sprite/icon.tex"},
		{aba.ClassIDSprite, "icon", "Sprite/icon.sprite.mskces"},
		{aba.ClassIDMesh, "dress.mmesh", "Mesh/dress.mmesh"},
		{aba.ClassIDAnimationClip, "idle.anm", "AnimationClip/idle.anm"},
		{aba.ClassIDSpriteAtlas, "icons.partsatlas", "SpriteAtlas/icons.partsatlas"},
		{aba.ClassIDSpriteAtlas, "icons.partsassets", "SpriteAtlas/icons.partsassets"},
		{aba.ClassIDCubemap, "ER_Sky.tex", "Cubemap/ER_Sky.tex"},
		{aba.ClassIDMaterial, "dress", "Material/dress.material.mskces"},
		{aba.ClassIDFont, "main", "Font/main.font.mskces"},
		{aba.ClassIDAnimatorController, "main", "AnimatorController/main.animatorcontroller.mskces"},
		{aba.ClassIDAnimator, "main", "Animator/main.animator.mskces"},
		{aba.ClassIDAnimatorOverrideController, "main", "AnimatorOverrideController/main.animatoroverridecontroller.mskces"},
		{aba.ClassIDShader, "toon", "Shader/toon.shader.mskces"},
		{aba.ClassIDMonoScript, "DepthLUT", "MonoScript/DepthLUT.monoscript.mskces"},
		{aba.ClassIDMonoBehaviour, "component", "MonoBehaviour/component.monobehaviour.mskces"},
		{aba.ClassIDAudioClip, "voice", "AudioClip/voice.audioclip.mskces"},
		{999999, "file.v2", "Type_999999/file.v2.unknown.mskces"},
	} {
		t.Run(test.path, func(t *testing.T) {
			path, err := canonicalUnpackRelativePath(test.classID, unityClassName(test.classID), test.name)
			if err != nil || filepath.ToSlash(path) != test.path {
				t.Fatalf("unpack path = %q, want %q, error = %v", path, test.path, err)
			}
			paths := []string{path}
			if unmarked, ok := strings.CutSuffix(path, ".mskces"); ok {
				paths = append(paths, unmarked)
				markedKey, err := canonicalAssetPathForID(path)
				if err != nil {
					t.Fatal(err)
				}
				unmarkedKey, err := canonicalAssetPathForID(unmarked)
				if err != nil || unmarkedKey != markedKey {
					t.Fatalf("PathID inputs %q and %q, error = %v", markedKey, unmarkedKey, err)
				}
			}
			for _, input := range paths {
				name := inferAssetNameForPack(input)
				if name != test.name {
					t.Fatalf("load name for %q = %q, want %q", input, name, test.name)
				}
				kind := inferKindForPack(name, input)
				if test.classID == aba.ClassIDTextAsset {
					if kind != "textasset" {
						t.Fatalf("kind = %q", kind)
					}
					continue
				}
				if id, ok := unityRawClassIDForKind(kind); !ok || id != test.classID || !isNativeUnityObjectPackPath(input, kind) {
					t.Fatalf("kind for %q = %q, ClassID = %d", input, kind, id)
				}
			}
		})
	}
}

func TestPackStandaloneUnityObjectLoadNames(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "objects")
	files := map[string]int32{
		"Font/title.font.mskces":             aba.ClassIDFont,
		"Shader/toon.shader":                 aba.ClassIDShader,
		"finish.material.mskces":             aba.ClassIDMaterial,
		"Type_999999/item.v1.unknown.mskces": 999999,
	}
	for rel, classID := range files {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		object := nativeUnityServiceTestObject(t, classID, inferAssetNameForPack(rel), 7)
		data, err := aba.EncodeNativeUnityObject(object)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := (&PackService{}).PackToAbaAndCt(root, "objects"); err != nil {
		t.Fatal(err)
	}
	_, af := readPackedAbaForTest(t, filepath.Join(parent, "objects.aba"))
	got := assetTypesByLoadName(t, af)
	for name, want := range map[string]int32{"title": aba.ClassIDFont, "toon": aba.ClassIDShader, "finish": aba.ClassIDMaterial, "item.v1": 999999} {
		if got[name] != want {
			t.Fatalf("load names and classes = %v, want %q to resolve to class %d", got, name, want)
		}
	}
	second := filepath.Join(parent, "unpacked")
	if err := (&AbaService{}).UnpackAba(filepath.Join(parent, "objects.aba"), second); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"Font/title.font.mskces", "Shader/toon.shader.mskces", "Material/finish.material.mskces", "Type_999999/item.v1.unknown.mskces"} {
		if !IsKCESRawUnityBytesFile(filepath.Join(second, rel)) {
			t.Errorf("expected unpacked MSKCESO1 object at %q", rel)
		}
	}
}

func TestStandaloneUnityObjectNamesOutsideTypeDirectories(t *testing.T) {
	for _, test := range []struct{ path, name, kind string }{
		{"body.material.mskces", "body", "material"},
		{"main.font", "main", "font"},
		{"UI.Toon.SHADER.MSKCES", "UI.Toon", "shader"},
		{"icon.tex.sprite", "icon.tex", "sprite"},
		{"atlas.texture2d.mskces", "atlas", "rawtexture2d"},
	} {
		name := inferAssetNameForPack(test.path)
		if kind := inferKindForPack(name, test.path); name != test.name || kind != test.kind {
			t.Errorf("packed %q as name %q kind %q, want %q and %q", test.path, name, kind, test.name, test.kind)
		}
	}
}

func TestPackServiceSkipsDerivedNativeObjectArtifacts(t *testing.T) {
	root := t.TempDir()
	tests := []struct {
		primary string
		derived string
	}{
		{primary: "Texture2D/sample.tex", derived: "Texture2D/sample.png"},
		{primary: "Texture2D/sample.tex", derived: "Texture2D/sample.dds"},
		{primary: "Mesh/sample.mmesh", derived: "Mesh/sample.glb"},
		{primary: "Sprite/icon.tex", derived: "Sprite/icon.png"},
		{primary: "Texture2D/atlas.texture2d.mskces", derived: "Texture2D/atlas.png"},
		{primary: "Texture2D/atlas.texture2d.mskces", derived: "Texture2D/atlas.dds"},
		{primary: "Sprite/sample.sprite.mskces", derived: "Sprite/sample.png"},
		{primary: "AudioClip/voice.audioclip.mskces", derived: "AudioClip/voice.ogg"},
		{primary: "title.font.mskces", derived: "title.font.mskces.json"},
		{primary: "Sprite/sample.sprite", derived: "Sprite/sample.png"},
		{primary: "AnimationClip/sample.anm", derived: "AnimationClip/sample.gltf"},
		{primary: "AudioClip/sample.audioclip", derived: "AudioClip/sample.ogg"},
		{primary: "Material/sample.material", derived: "Material/sample.material.json"},
		{primary: "Type_999999/sample.unknown.mskces", derived: "Type_999999/sample.unknown.mskces.json"},
	}
	for _, test := range tests {
		primary := filepath.Join(root, filepath.FromSlash(test.primary))
		derived := filepath.Join(root, filepath.FromSlash(test.derived))
		if err := os.MkdirAll(filepath.Dir(primary), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(primary, []byte("primary"), 0644); err != nil {
			t.Fatal(err)
		}
		if !shouldSkipDerivedPackInput(derived) {
			t.Errorf("derived artifact %q was not skipped for %q", test.derived, test.primary)
		}
		if err := os.Remove(primary); err != nil {
			t.Fatal(err)
		}
		if shouldSkipDerivedPackInput(derived) {
			t.Errorf("derived artifact %q was skipped without its primary file", test.derived)
		}
	}
}

func readPackedAbaForTest(t *testing.T, path string) (*aba.Aba, *aba.AssetsFile) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := aba.ReadAba(f)
	if err != nil {
		f.Close()
		t.Fatal(err)
	}
	serialized, err := bundle.GetFileData(0)
	if err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	af, err := aba.ReadAssetsFile(serialized)
	if err != nil {
		t.Fatal(err)
	}
	return bundle, af
}

func TestPackDefaultOutputNameStripsUnpackSuffix(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "mymod.aba_unpacked")
	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contentDir, "mymod.menuassets"), []byte("menu"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := (&PackService{}).PackToAbaAndCt(contentDir, ""); err != nil {
		t.Fatalf("PackToAbaAndCt: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "mymod.aba")); err != nil {
		t.Fatalf("default output name did not strip the .aba_unpacked suffix: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "mymod.ct")); err != nil {
		t.Fatalf("ct output missing: %v", err)
	}
}

func TestPackRejectsOutputCollidingWithSourceDirectory(t *testing.T) {
	for _, tt := range []struct {
		name              string
		outputBaseName    string
		trailingSeparator bool
	}{
		{name: "default output name"},
		{name: "explicit -o matching directory name", outputBaseName: "parts_crc.prerelease001"},
		{name: "trailing separator", trailingSeparator: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			parent := t.TempDir()
			input := filepath.Join(parent, "parts_crc.prerelease001.aba")
			if err := os.Mkdir(input, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(input, "parts_crc.prerelease001.menuassets"), []byte("menu"), 0644); err != nil {
				t.Fatal(err)
			}
			dirPath := input
			if tt.trailingSeparator {
				dirPath += string(os.PathSeparator)
			}
			err := (&PackService{}).PackToAbaAndCt(dirPath, tt.outputBaseName)
			if err == nil || !strings.Contains(err.Error(), "resolves to the source directory") {
				t.Fatalf("PackToAbaAndCt error = %v, want source-directory collision", err)
			}
			if !strings.Contains(err.Error(), "parts_crc.prerelease001.aba_unpacked") {
				t.Fatalf("error does not suggest renaming the source directory: %v", err)
			}
			if _, statErr := os.Stat(filepath.Join(parent, "parts_crc.prerelease001.ct")); !os.IsNotExist(statErr) {
				t.Fatalf("collision check did not run before writing: %v", statErr)
			}
			entries, readErr := os.ReadDir(input)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if len(entries) != 1 || entries[0].Name() != "parts_crc.prerelease001.menuassets" {
				t.Fatalf("source directory changed: %v", entries)
			}
		})
	}
}

func TestPartsAssetsNameMismatchWarning(t *testing.T) {
	tests := []struct {
		name      string
		manifest  ModManifest
		container partsAssetsContainer
		warn      bool
	}{
		{
			name: "matching menuassets",
			manifest: ModManifest{Name: "mymod", Assets: []ModAsset{
				{Name: "mymod.menuassets"}, {Name: "body.tex"},
			}},
			container: partsAssetsContainers[0],
		},
		{
			name: "mismatched menuassets",
			manifest: ModManifest{Name: "mymod.aba_unpacked", Assets: []ModAsset{
				{Name: "mymod.menuassets"},
			}},
			container: partsAssetsContainers[0],
			warn:      true,
		},
		{
			name: "uppercase bundle name still matches its container",
			manifest: ModManifest{Name: "MyMod", Assets: []ModAsset{
				{Name: "MyMod.menuassets"},
			}},
			container: partsAssetsContainers[0],
		},
		{
			name: "no menuassets",
			manifest: ModManifest{Name: "whatever", Assets: []ModAsset{
				{Name: "body.tex"},
			}},
			container: partsAssetsContainers[0],
		},
		{
			name: "matching materialassets",
			manifest: ModManifest{Name: "mymod", Assets: []ModAsset{
				{Name: "mymod.materialassets"},
			}},
			container: partsAssetsContainers[1],
		},
		{
			name: "mismatched materialassets",
			manifest: ModManifest{Name: "mymod", Assets: []ModAsset{
				{Name: "other.materialassets"},
			}},
			container: partsAssetsContainers[1],
			warn:      true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warning := partsAssetsNameMismatchWarning(tt.manifest, tt.container)
			if (warning != "") != tt.warn {
				t.Fatalf("warning = %q, want warn=%v", warning, tt.warn)
			}
		})
	}
}

func TestPackNameCaseWarning(t *testing.T) {
	if warning := packNameCaseWarning("mymod_2"); warning != "" {
		t.Fatalf("lowercase name warning = %q", warning)
	}
	warning := packNameCaseWarning("Override")
	if warning == "" {
		t.Fatal("uppercase name produced no warning")
	}
	if !strings.Contains(warning, "-o override,") {
		t.Fatalf("warning does not suggest the lowercase name: %q", warning)
	}
	warning = packNameCaseWarning("Parts_CRC.Prerelease001.ABA")
	if !strings.Contains(warning, "-o parts_crc.prerelease001,") || strings.Contains(warning, "prerelease001.aba,") {
		t.Fatalf("warning kept the .aba suffix in the -o suggestion: %q", warning)
	}
}

func TestMaterialAssetsLookupWarnings(t *testing.T) {
	dir := t.TempDir()
	container := "mymod.materialassets"
	names := []string{"reachable.mate", "no_extension", "MixedCase.mate"}
	assets := &serializationKCES.MaterialAssets{FileName: &container}
	for index := range names {
		material := serializationKCES.NewMaterial()
		material.FileName = &names[index]
		assets.Assets = append(assets.Assets, material)
	}
	encoded, err := serializationKCES.EncodeMaterialAssets(assets)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, container), encoded, 0644); err != nil {
		t.Fatal(err)
	}

	manifest := ModManifest{Name: "mymod", Assets: []ModAsset{{Name: container, Path: container}}}
	warnings := materialAssetsLookupWarnings(manifest, dir)
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want exactly one", warnings)
	}
	for _, want := range []string{"no_extension", "MixedCase.mate"} {
		if !strings.Contains(warnings[0], want) {
			t.Errorf("warning does not mention %q: %q", want, warnings[0])
		}
	}
	if strings.Contains(warnings[0], "reachable.mate,") || strings.Contains(warnings[0], ", reachable.mate") {
		t.Errorf("warning reports the reachable entry: %q", warnings[0])
	}

	assets.Assets = assets.Assets[:1]
	encoded, err = serializationKCES.EncodeMaterialAssets(assets)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, container), encoded, 0644); err != nil {
		t.Fatal(err)
	}
	if warnings := materialAssetsLookupWarnings(manifest, dir); len(warnings) != 0 {
		t.Fatalf("warnings for reachable entries = %v", warnings)
	}
}

func TestMaterialAssetsLookupWarningsAcceptOfficialContainers(t *testing.T) {
	matches := make([]string, 0)
	for _, path := range kcesfixtures.PartsSamplePaths(t) {
		if strings.EqualFold(filepath.Ext(path), ".materialassets") {
			matches = append(matches, path)
		}
	}
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		assets, err := serializationKCES.DecodeMaterialAssets(data)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(path)
		warning := materialAssetsEntryLookupWarning(name, assets)
		// crc_nt008_accha009 是官方数据中确实无法被查找到的混合大小写条目
		// crc_nt008_accha009 carries the mixed-case entries that official data genuinely cannot look up
		if name == "crc_nt008_accha009.materialassets" {
			if warning == "" {
				t.Errorf("%s: known unreachable entries produced no warning", name)
			}
			continue
		}
		if warning != "" {
			t.Errorf("%s: unexpected warning %q", name, warning)
		}
	}
}
