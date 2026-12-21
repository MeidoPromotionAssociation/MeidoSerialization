package application

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	serializationCOM3D2 "github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/COM3D2"
	serializationKCES "github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES"
	"github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES/aba"
	KCESService "github.com/MeidoPromotionAssociation/MeidoSerialization/v2/service/KCES"
)

func TestEngineDetectConvertValidateMenu(t *testing.T) {
	ctx := context.Background()
	engine := NewEngine(EngineOptions{})
	native := syntheticMenuBytes(t)

	detection, err := engine.Detect(ctx, NewBytesSource("sample.menu", native))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if detection.FormatID != "com3d2.menu" || detection.Representation != RepresentationNative {
		t.Fatalf("detection = %+v", detection)
	}

	artifact, editingJSON, err := engine.ConvertBytes(ctx, ConvertRequest{
		Source: NewBytesSource("sample.menu", native),
		To:     RepresentationEditingJSON,
	})
	if err != nil {
		t.Fatalf("Convert to editing JSON: %v", err)
	}
	if artifact.Name != "sample.menu.json" || artifact.FormatID != "com3d2.menu" || !json.Valid(editingJSON) {
		t.Fatalf("editing artifact = %+v, JSON valid=%v", artifact, json.Valid(editingJSON))
	}
	if _, err := engine.Validate(ctx, NewBytesSource(artifact.Name, editingJSON), ""); err != nil {
		t.Fatalf("Validate editing JSON: %v", err)
	}

	backArtifact, back, err := engine.ConvertBytes(ctx, ConvertRequest{
		Source: NewBytesSource(artifact.Name, editingJSON),
		To:     RepresentationNative,
	})
	if err != nil {
		t.Fatalf("Convert to native: %v", err)
	}
	if backArtifact.Name != "sample.menu" {
		t.Fatalf("native output name = %q", backArtifact.Name)
	}
	decoded, err := serializationCOM3D2.ReadMenu(bufio.NewReader(bytes.NewReader(back)))
	if err != nil {
		t.Fatalf("read converted menu: %v", err)
	}
	if decoded.Signature != serializationCOM3D2.MenuSignature || decoded.ItemName != "Synthetic Item" || len(decoded.Commands) != 1 {
		t.Fatalf("converted menu = %+v", decoded)
	}
}

func TestNativeUnityObjectEditingRoundTrip(t *testing.T) {
	ctx := context.Background()
	engine := NewEngine(EngineOptions{})
	texture, err := aba.NewNativeTexture2DObject("body", 1, 1, []byte{1, 2, 3, 255})
	if err != nil {
		t.Fatal(err)
	}
	data, err := aba.WriteTexture2D(texture)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"body.tex", "body.texture2d", "body.texture2d.mskces", "body.MSKCES"} {
		t.Run(name, func(t *testing.T) {
			artifact, editing, err := engine.ConvertBytes(ctx, ConvertRequest{
				Source: NewBytesSource(name, data), To: RepresentationEditingJSON,
			})
			if err != nil || artifact.Name != name+".json" || artifact.FormatID != "kces.bytes" {
				t.Fatalf("editing artifact = %+v, error = %v", artifact, err)
			}
			input := NewBytesSource(artifact.Name, editing)
			if _, err := engine.Validate(ctx, input, ""); err != nil {
				t.Fatal(err)
			}
			native, restored, err := engine.ConvertBytes(ctx, ConvertRequest{Source: input, To: RepresentationNative})
			if err != nil || native.Name != name || !bytes.Equal(restored, data) {
				t.Fatalf("native artifact = %+v, error = %v", native, err)
			}
		})
	}
}

func TestDefaultRegistryIncludesDanceAndPersetFormats(t *testing.T) {
	registry := DefaultRegistry()
	for _, id := range []string{"com3d2.timeline", "com3d2.object_data", "kces.preset"} {
		format, ok := registry.Lookup(id)
		if !ok || !format.Capability.Convert {
			t.Fatalf("registry lookup %q = %+v, ok=%v", id, format, ok)
		}
	}
	format, _ := registry.Lookup("kces.preset")
	if len(format.NativeSuffixes) != 2 || format.NativeSuffixes[1] != ".perset" {
		t.Fatalf("KCES preset suffixes = %v", format.NativeSuffixes)
	}
}

func TestKCESOutputLimitMapsToResourceExhausted(t *testing.T) {
	if code := pathConversionErrorCode(KCESService.ErrConversionOutputLimitExceeded); code != CodeResourceExhausted {
		t.Fatalf("KCES output-limit code = %s", code)
	}
}

func TestFormatNamesPreserveJSONBasenameAndCase(t *testing.T) {
	format, ok := DefaultRegistry().Lookup("com3d2.menu")
	if !ok {
		t.Fatal("menu format is not registered")
	}
	input := formatInputName(format, "SAMPLE.JSON", RepresentationNative)
	if input != "SAMPLE.JSON" {
		t.Fatalf("native input name = %q", input)
	}
	if got := formatOutputName(format, input, RepresentationNative); got != "SAMPLE" {
		t.Fatalf("native output name = %q", got)
	}
	if got := formatOutputName(format, "sample.menu", RepresentationEditingJSON); got != "sample.menu.json" {
		t.Fatalf("editing output name = %q", got)
	}
	preset, ok := DefaultRegistry().Lookup("kces.preset")
	if !ok {
		t.Fatal("KCES preset format is not registered")
	}
	if input := formatInputName(preset, "hero.perset", RepresentationEditingJSON); input != "hero.perset" {
		t.Fatalf("perset input name = %q", input)
	}
	if got := formatOutputName(preset, "hero.perset", RepresentationEditingJSON); got != "hero.perset.json" {
		t.Fatalf("perset JSON output name = %q", got)
	}
	if got := formatOutputName(preset, "hero.perset.json", RepresentationNative); got != "hero.perset" {
		t.Fatalf("perset native output name = %q", got)
	}
}

func TestEngineDetectsAndConvertsDanceFormats(t *testing.T) {
	var timeline bytes.Buffer
	if err := (&serializationCOM3D2.TimelineData{TotalFrame: 0, FrameRate: 60}).Dump(&timeline); err != nil {
		t.Fatal(err)
	}
	var objectData bytes.Buffer
	if err := (&serializationCOM3D2.DanceObjectData{}).Dump(&objectData); err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(EngineOptions{})
	ctx := context.Background()
	for _, test := range []struct {
		name   string
		data   []byte
		format string
	}{
		{name: "timeline_data.bytes", data: timeline.Bytes(), format: "com3d2.timeline"},
		{name: "maid_data.bytes", data: objectData.Bytes(), format: "com3d2.object_data"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := NewBytesSource(test.name, test.data)
			detection, err := engine.Detect(ctx, source)
			if err != nil || detection.FormatID != test.format || detection.Representation != RepresentationNative {
				t.Fatalf("native detection = %+v, err=%v", detection, err)
			}
			artifact, editing, err := engine.ConvertBytes(ctx, ConvertRequest{Source: source, To: RepresentationEditingJSON})
			if err != nil || artifact.FormatID != test.format || !json.Valid(editing) {
				t.Fatalf("native conversion = %+v, JSON=%v, err=%v", artifact, json.Valid(editing), err)
			}
			jsonDetection, err := engine.Detect(ctx, NewBytesSource(artifact.Name, editing))
			if err != nil || jsonDetection.FormatID != test.format || jsonDetection.Representation != RepresentationEditingJSON {
				t.Fatalf("JSON detection = %+v, err=%v", jsonDetection, err)
			}
			back, _, err := engine.ConvertBytes(ctx, ConvertRequest{Source: NewBytesSource(artifact.Name, editing), To: RepresentationNative})
			if err != nil || back.Name != test.name || back.FormatID != test.format {
				t.Fatalf("native round trip artifact = %+v, err=%v", back, err)
			}
		})
	}
	_, timelineJSON, err := engine.ConvertBytes(ctx, ConvertRequest{
		Source: NewBytesSource("timeline_data.bytes", timeline.Bytes()), To: RepresentationEditingJSON,
	})
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := engine.Detect(ctx, NewBytesSource("renamed.bytes.json", timelineJSON))
	if err != nil || renamed.FormatID != "com3d2.timeline" {
		t.Fatalf("renamed timeline JSON detection = %+v, err=%v", renamed, err)
	}
	if _, err := engine.Detect(ctx, NewBytesSource("fake.bytes.json", []byte(`{"ok":true}`))); CodeOf(err) != CodeUnsupported {
		t.Fatalf("unmarked dance JSON error = %v", err)
	}
}

func TestEngineDoesNotExposeOversizedPathConverterOutput(t *testing.T) {
	ctx := context.WithValue(context.Background(), conversionContextKey{}, "original")
	var receivedContext context.Context
	var receivedLimit int64
	registry, err := NewRegistry([]Format{
		format("TEST", "large", "input.large", []string{".large"}, pathConverter{
			toEditing: func(callbackContext context.Context, _, output string, maxOutputBytes int64) error {
				receivedContext = callbackContext
				receivedLimit = maxOutputBytes
				return os.WriteFile(output, bytes.Repeat([]byte{'x'}, 65), 0644)
			},
			toNative: func(_ context.Context, _, output string, _ int64) error {
				return os.WriteFile(output, []byte("native"), 0644)
			},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(EngineOptions{Registry: registry, MaxInputBytes: 128, MaxOutputBytes: 64})
	artifact, output, err := engine.ConvertBytes(ctx, ConvertRequest{
		Source: NewBytesSource("sample.large", []byte("input")), FormatID: "test.large", To: RepresentationEditingJSON,
	})
	if CodeOf(err) != CodeResourceExhausted {
		t.Fatalf("oversized converter error = %v", err)
	}
	if artifact != (Artifact{}) || len(output) != 0 {
		t.Fatalf("oversized converter leaked artifact=%+v output=%d", artifact, len(output))
	}
	if receivedContext != ctx || receivedContext.Value(conversionContextKey{}) != "original" {
		t.Fatal("converter did not receive the original context")
	}
	if receivedLimit != 64 {
		t.Fatalf("converter output limit = %d, want 64", receivedLimit)
	}
}

type conversionContextKey struct{}

func TestEngineRejectsConverterOutputWhenContextCanceledAfterCallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	registry, err := NewRegistry([]Format{
		format("TEST", "cancel", "input.cancel", []string{".cancel"}, pathConverter{
			toEditing: func(callbackContext context.Context, _, output string, maxOutputBytes int64) error {
				if callbackContext != ctx || maxOutputBytes != 64 {
					t.Fatalf("callback context or limit changed")
				}
				if err := os.WriteFile(output, []byte("editing"), 0644); err != nil {
					return err
				}
				cancel()
				return nil
			},
			toNative: func(context.Context, string, string, int64) error { return nil },
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(EngineOptions{Registry: registry, MaxInputBytes: 128, MaxOutputBytes: 64})
	artifact, output, err := engine.ConvertBytes(ctx, ConvertRequest{
		Source: NewBytesSource("sample.cancel", []byte("input")), FormatID: "test.cancel", To: RepresentationEditingJSON,
	})
	if CodeOf(err) != CodeCanceled {
		t.Fatalf("canceled converter error = %v", err)
	}
	if artifact != (Artifact{}) || len(output) != 0 {
		t.Fatalf("canceled converter leaked artifact=%+v output=%d", artifact, len(output))
	}
}

func TestEngineRejectsEditingJSONOutsidePublishedSchema(t *testing.T) {
	engine := NewEngine(EngineOptions{})
	_, valid, err := engine.ConvertBytes(context.Background(), ConvertRequest{
		Source: NewBytesSource("sample.menu", syntheticMenuBytes(t)), To: RepresentationEditingJSON,
	})
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(valid, &object); err != nil {
		t.Fatal(err)
	}
	object["schemaForbiddenField"] = true
	unknown, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string][]byte{
		"unknown field": unknown,
		"second value":  append(append([]byte(nil), valid...), []byte("\n{}")...),
	} {
		t.Run(name, func(t *testing.T) {
			source := NewBytesSource("sample.menu.json", body)
			if _, err := engine.Validate(context.Background(), source, "com3d2.menu"); CodeOf(err) != CodeInvalidArgument {
				t.Fatalf("Validate error = %v", err)
			}
			if _, _, err := engine.ConvertBytes(context.Background(), ConvertRequest{
				Source: source, FormatID: "com3d2.menu", To: RepresentationNative,
			}); CodeOf(err) != CodeInvalidArgument {
				t.Fatalf("Convert error = %v", err)
			}
		})
	}
}

func TestEngineRejectsColliderObjectThatDoesNotMatchDiscriminator(t *testing.T) {
	valid, err := json.Marshal(&serializationKCES.ColliderPackage{
		Version: 1000,
		Colliders: []*serializationKCES.ColliderRef{{
			Type:     serializationKCES.ColliderTypeCapsule,
			Collider: serializationKCES.NewColliderCapsule(),
		}},
		LimbEnableList: []*serializationKCES.ColliderState{{Version: 1000, LimbType: 0, IsEnable: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := NewEngine(EngineOptions{})
	if _, err := engine.Validate(context.Background(), NewBytesSource("sample.dbcol.json", valid), "kces.dbcol"); err != nil {
		t.Fatalf("valid capsule editing JSON rejected: %v", err)
	}

	var colliderPackage map[string]any
	if err := json.Unmarshal(valid, &colliderPackage); err != nil {
		t.Fatal(err)
	}
	colliders := colliderPackage["colliders"].([]any)
	collider := colliders[0].(map[string]any)
	collider["type"] = float64(serializationKCES.ColliderTypePlane)
	mismatched, err := json.Marshal(colliderPackage)
	if err != nil {
		t.Fatal(err)
	}

	source := NewBytesSource("sample.dbcol.json", mismatched)
	if _, err := engine.Validate(context.Background(), source, "kces.dbcol"); CodeOf(err) != CodeInvalidArgument || !strings.Contains(err.Error(), "published schema") {
		t.Fatalf("Validate mismatch error = %v", err)
	}
	if _, _, err := engine.ConvertBytes(context.Background(), ConvertRequest{
		Source: source, FormatID: "kces.dbcol", To: RepresentationNative,
	}); CodeOf(err) != CodeInvalidArgument || !strings.Contains(err.Error(), "published schema") {
		t.Fatalf("Convert mismatch error = %v", err)
	}
}

func TestEngineAcceptsUTF8BOMEditingJSON(t *testing.T) {
	engine := NewEngine(EngineOptions{})
	_, editingJSON, err := engine.ConvertBytes(context.Background(), ConvertRequest{
		Source: NewBytesSource("sample.menu", syntheticMenuBytes(t)), To: RepresentationEditingJSON,
	})
	if err != nil {
		t.Fatal(err)
	}
	withBOM := append([]byte{0xef, 0xbb, 0xbf}, editingJSON...)
	source := NewBytesSource("sample.menu.json", withBOM)
	if _, err := engine.Validate(context.Background(), source, "com3d2.menu"); err != nil {
		t.Fatalf("Validate BOM-prefixed editing JSON: %v", err)
	}
	artifact, native, err := engine.ConvertBytes(context.Background(), ConvertRequest{
		Source: source, FormatID: "com3d2.menu", To: RepresentationNative,
	})
	if err != nil {
		t.Fatalf("Convert BOM-prefixed editing JSON: %v", err)
	}
	if artifact.Name != "sample.menu" || len(native) == 0 {
		t.Fatalf("native artifact = %+v, bytes=%d", artifact, len(native))
	}
}

func syntheticMenuBytes(t *testing.T) []byte {
	t.Helper()
	menu := &serializationCOM3D2.Menu{
		Signature: serializationCOM3D2.MenuSignature,
		Version:   1000, SrcFileName: "sample.menu", ItemName: "Synthetic Item",
		Category: "head", InfoText: "test", Commands: []serializationCOM3D2.Command{{Command: "name", Args: []string{"synthetic"}}},
	}
	var output bytes.Buffer
	if err := menu.Dump(&output); err != nil {
		t.Fatalf("dump synthetic menu: %v", err)
	}
	return output.Bytes()
}
