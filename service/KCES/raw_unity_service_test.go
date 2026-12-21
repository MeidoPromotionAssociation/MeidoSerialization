package KCES

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES/aba"
)

func TestRawUnityObjectService_NativeObjectJSONEditsTypeTreeValue(t *testing.T) {
	tmpDir := t.TempDir()
	directory := filepath.Join(tmpDir, "Material")
	if err := os.Mkdir(directory, 0755); err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(directory, "sample.material")
	object := nativeUnityServiceTestObject(t, aba.ClassIDMaterial, "sample", 17)
	encoded, err := aba.EncodeNativeUnityObject(object)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inputPath, encoded, 0644); err != nil {
		t.Fatal(err)
	}
	if !IsKCESRawUnityBytesFile(inputPath) {
		t.Fatalf("native .material file was not detected")
	}

	service := &RawUnityObjectService{}
	jsonPath := inputPath + ".json"
	if err := service.ConvertRawUnityObjectToJson(TestConversionContext, inputPath, jsonPath, TestConversionMaxOutput); err != nil {
		t.Fatal(err)
	}
	if !IsKCESRawUnityBytesJSONFile(jsonPath) {
		t.Fatalf("native object JSON was not detected")
	}
	var envelope RawUnityObjectEnvelope
	if err := json.Unmarshal(mustReadServiceFile(t, jsonPath), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Format != NativeUnityObjectJSONFormat || envelope.ReadOnly || envelope.SchemaBase64 == "" || envelope.TypeTree == nil || envelope.TypeTree.Value == nil {
		t.Fatalf("unexpected native object envelope: %+v", envelope)
	}
	custom := typeTreeJSONChild(envelope.TypeTree.Value, "m_Custom")
	if custom == nil {
		t.Fatalf("native object JSON has no m_Custom field")
	}
	custom.Value = float64(23)
	modifiedJSON, err := json.MarshalIndent(&envelope, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, append(modifiedJSON, '\n'), 0644); err != nil {
		t.Fatal(err)
	}

	outputPath := filepath.Join(directory, "edited.material")
	if err := service.ConvertJsonToRawUnityObject(TestConversionContext, jsonPath, outputPath, TestConversionMaxOutput); err != nil {
		t.Fatal(err)
	}
	restored, err := aba.ReadNativeUnityObject(mustReadServiceFile(t, outputPath))
	if err != nil {
		t.Fatal(err)
	}
	value, err := restored.DecodeValue()
	if err != nil {
		t.Fatal(err)
	}
	if got := value.Field("m_Custom").Value; got != int64(23) {
		t.Fatalf("edited m_Custom = %#v, want 23", got)
	}
}

func TestRawUnityObjectService_AllPromisedNativeClassesRoundTripEditableJSON(t *testing.T) {
	tests := []struct {
		path    string
		classID int32
	}{
		{path: "Mesh/sample.mmesh", classID: aba.ClassIDMesh},
		{path: "Texture2D/sample.texture2d", classID: aba.ClassIDTexture2D},
		{path: "Sprite/sample.sprite.mskces", classID: aba.ClassIDSprite},
		{path: "SpriteAtlas/sample.partsatlas", classID: aba.ClassIDSpriteAtlas},
		{path: "AnimationClip/sample.anm", classID: aba.ClassIDAnimationClip},
		{path: "Material/sample.material.mskces", classID: aba.ClassIDMaterial},
		{path: "MonoBehaviour/sample.monobehaviour.mskces", classID: aba.ClassIDMonoBehaviour},
	}
	service := &RawUnityObjectService{}
	for _, test := range tests {
		test := test
		t.Run(filepath.ToSlash(test.path), func(t *testing.T) {
			inputPath := filepath.Join(t.TempDir(), filepath.FromSlash(test.path))
			if err := os.MkdirAll(filepath.Dir(inputPath), 0755); err != nil {
				t.Fatal(err)
			}
			object := nativeUnityServiceTestObject(t, test.classID, "sample", 17)
			encoded, err := aba.EncodeNativeUnityObject(object)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(inputPath, encoded, 0644); err != nil {
				t.Fatal(err)
			}
			jsonPath := inputPath + ".json"
			if err := service.ConvertRawUnityObjectToJson(TestConversionContext, inputPath, jsonPath, TestConversionMaxOutput); err != nil {
				t.Fatal(err)
			}
			var envelope RawUnityObjectEnvelope
			if err := json.Unmarshal(mustReadServiceFile(t, jsonPath), &envelope); err != nil {
				t.Fatal(err)
			}
			if envelope.ReadOnly || envelope.ClassID != test.classID || envelope.SchemaBase64 == "" || envelope.TypeTree == nil {
				t.Fatalf("unexpected editable envelope: %+v", envelope)
			}
			custom := typeTreeJSONChild(envelope.TypeTree.Value, "m_Custom")
			if custom == nil {
				t.Fatal("editable JSON has no m_Custom field")
			}
			custom.Value = float64(29)
			modified, err := json.Marshal(&envelope)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(jsonPath, modified, 0644); err != nil {
				t.Fatal(err)
			}
			outputPath := filepath.Join(filepath.Dir(inputPath), "edited"+filepath.Ext(inputPath))
			if err := service.ConvertJsonToRawUnityObject(TestConversionContext, jsonPath, outputPath, TestConversionMaxOutput); err != nil {
				t.Fatal(err)
			}
			restored, err := aba.ReadNativeUnityObject(mustReadServiceFile(t, outputPath))
			if err != nil {
				t.Fatal(err)
			}
			value, err := restored.DecodeValue()
			if err != nil {
				t.Fatal(err)
			}
			if restored.ClassID != test.classID || value.Field("m_Custom").Value != int64(29) {
				t.Fatalf("restored ClassID=%d m_Custom=%#v", restored.ClassID, value.Field("m_Custom").Value)
			}
		})
	}
}

func TestRawUnityObjectService_AudioClipJSONReplacesInlinePayload(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "AudioClip", "sample.audioclip")
	if err := os.MkdirAll(filepath.Dir(inputPath), 0755); err != nil {
		t.Fatal(err)
	}
	object := nativeUnityAudioServiceTestObject(t, []byte("OggSsource"))
	encoded, err := aba.EncodeNativeUnityObject(object)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inputPath, encoded, 0644); err != nil {
		t.Fatal(err)
	}
	service := &RawUnityObjectService{}
	jsonPath := inputPath + ".json"
	if err := service.ConvertRawUnityObjectToJson(TestConversionContext, inputPath, jsonPath, TestConversionMaxOutput); err != nil {
		t.Fatal(err)
	}
	var envelope RawUnityObjectEnvelope
	if err := json.Unmarshal(mustReadServiceFile(t, jsonPath), &envelope); err != nil {
		t.Fatal(err)
	}
	replacement := []byte("RIFF\x04\x00\x00\x00WAVE")
	envelope.ResourceDataBase64 = base64.StdEncoding.EncodeToString(replacement)
	modified, err := json.Marshal(&envelope)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jsonPath, modified, 0644); err != nil {
		t.Fatal(err)
	}
	outputPath := filepath.Join(filepath.Dir(inputPath), "edited.audioclip")
	if err := service.ConvertJsonToRawUnityObject(TestConversionContext, jsonPath, outputPath, TestConversionMaxOutput); err != nil {
		t.Fatal(err)
	}
	restored, err := aba.ReadAudioClip(mustReadServiceFile(t, outputPath))
	if err != nil {
		t.Fatal(err)
	}
	audioData, err := restored.AudioData()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(audioData, replacement) {
		t.Fatalf("restored AudioClip payload = %q, want %q", audioData, replacement)
	}
}

func TestRawUnityObjectService_UnknownClassTypeTreeViewIsReadOnly(t *testing.T) {
	tmpDir := t.TempDir()
	directory := filepath.Join(tmpDir, "Type_999999")
	if err := os.Mkdir(directory, 0755); err != nil {
		t.Fatal(err)
	}
	inputPath := filepath.Join(directory, "sample.unknown.mskces")
	object := nativeUnityServiceTestObject(t, 999999, "unknown", 7)
	encoded, err := aba.EncodeNativeUnityObject(object)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inputPath, encoded, 0644); err != nil {
		t.Fatal(err)
	}

	service := &RawUnityObjectService{}
	envelope, err := service.ReadRawUnityObjectFile(inputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !envelope.ReadOnly || envelope.SchemaBase64 != "" || envelope.TypeTree == nil || envelope.TypeTree.Value == nil {
		t.Fatalf("unexpected unknown-class envelope: %+v", envelope)
	}
	jsonData, err := json.Marshal(&envelope)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := decodeNativeUnityObjectEditingJSON(jsonData); err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Fatalf("read-only conversion error = %v", err)
	}
}

func TestEditableTypeTreeJSONDoesNotValidateDigestFields(t *testing.T) {
	source := bytes.Repeat([]byte{0x5a}, 1024)
	jsonValue := editableTypeTreeJSONValue(&aba.TypeTreeValue{TypeName: "TypelessData", Name: "m_Data", Value: source})
	jsonValue.Bytes.Length = 1
	jsonValue.Bytes.SHA256 = "deliberately-not-a-hash"
	restored, err := editableTypeTreeValueFromJSON(jsonValue)
	if err != nil {
		t.Fatal(err)
	}
	if data, ok := restored.Value.([]byte); !ok || !bytes.Equal(data, source) {
		t.Fatalf("restored bytes differ from editable data")
	}
}

// TestEditableTypeTreeJSONRoundTripsNonFiniteFloats 校验空 MinMaxAABB 用到的正负无穷与 NaN 能写入编辑 JSON 并原样恢复
// TestEditableTypeTreeJSONRoundTripsNonFiniteFloats verifies that the infinities and NaN used by an empty MinMaxAABB survive editing JSON unchanged
func TestEditableTypeTreeJSONRoundTripsNonFiniteFloats(t *testing.T) {
	source := &aba.TypeTreeValue{
		TypeName: "MinMaxAABB",
		Name:     "data",
		Children: []*aba.TypeTreeValue{
			{TypeName: "float", Name: "singlePositive", Value: float32(math.Inf(1))},
			{TypeName: "float", Name: "singleNegative", Value: float32(math.Inf(-1))},
			{TypeName: "float", Name: "singleNotANumber", Value: float32(math.NaN())},
			{TypeName: "float", Name: "singleFinite", Value: float32(1.5)},
			{TypeName: "double", Name: "doublePositive", Value: math.Inf(1)},
			{TypeName: "double", Name: "doubleNotANumber", Value: math.NaN()},
		},
	}
	data, err := json.Marshal(editableTypeTreeJSONValue(source))
	if err != nil {
		t.Fatalf("marshal non-finite TypeTree floats: %v", err)
	}
	for _, want := range []string{`"Infinity"`, `"-Infinity"`, `"NaN"`, `1.5`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("editing JSON %s does not contain %s", data, want)
		}
	}

	var document TypeTreeJSONValue
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	restored, err := editableTypeTreeValueFromJSON(&document)
	if err != nil {
		t.Fatalf("restore non-finite TypeTree floats: %v", err)
	}
	if len(restored.Children) != len(source.Children) {
		t.Fatalf("restored %d children, want %d", len(restored.Children), len(source.Children))
	}
	for index, child := range source.Children {
		got := restored.Children[index]
		if got.TypeName != child.TypeName || got.Name != child.Name {
			t.Fatalf("child[%d] is %s %s, want %s %s", index, got.TypeName, got.Name, child.TypeName, child.Name)
		}
		if !sameFloatBits(child.Value, got.Value) {
			t.Fatalf("child[%d] %s restored as %#v, want %#v", index, child.Name, got.Value, child.Value)
		}
	}
}

// TestEditableTypeTreeJSONRejectsUnrepresentableFloats 校验超出 Float32 范围的有限值和非数字文本仍被拒绝
// TestEditableTypeTreeJSONRejectsUnrepresentableFloats verifies that finite values outside the Float32 range and non-numeric text are still rejected
func TestEditableTypeTreeJSONRejectsUnrepresentableFloats(t *testing.T) {
	tests := []struct {
		name     string
		typeName string
		value    interface{}
	}{
		{name: "finite double above Float32", typeName: "float", value: math.MaxFloat64},
		{name: "finite double below Float32", typeName: "float", value: -math.MaxFloat64},
		{name: "non-numeric text as Float32", typeName: "float", value: "very large"},
		{name: "non-numeric text as Float64", typeName: "double", value: "very large"},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			if _, err := editableTypeTreeScalarFromJSON(test.typeName, test.value); err == nil {
				t.Fatalf("%s %#v was accepted", test.typeName, test.value)
			}
		})
	}
}

// TestNativeUnityObjectRoundTripsOfficialMeshWithEmptyBonesAABB 校验官方 Mesh 的空 m_BonesAABB 哨兵值能互转且原生字节不变
// Unity 把没有蒙皮顶点的骨骼 AABB 初始化为 m_Min 正无穷、m_Max 负无穷，JSON 没有对应的数字面量
// TestNativeUnityObjectRoundTripsOfficialMeshWithEmptyBonesAABB verifies that the empty m_BonesAABB sentinel of an official Mesh round trips and leaves the native bytes unchanged
// Unity initializes the AABB of a bone without skinned vertices to positive infinity in m_Min and negative infinity in m_Max, and JSON has no matching number literal
func TestNativeUnityObjectRoundTripsOfficialMeshWithEmptyBonesAABB(t *testing.T) {
	sample := filepath.Join("..", "..", "testdata", "KCES", "nt008_team_star_glass.aba")
	if _, err := os.Stat(sample); err != nil {
		t.Skipf("sample not available: %v", err)
	}
	root := filepath.Join(t.TempDir(), "unpacked")
	if err := (&AbaService{}).UnpackAba(sample, root); err != nil {
		t.Fatalf("unpack sample ABA: %v", err)
	}
	meshPath := filepath.Join(root, "Mesh", "nt008_team_star_glass.mmesh")
	before, err := os.ReadFile(meshPath)
	if err != nil {
		t.Fatalf("read unpacked Mesh: %v", err)
	}

	service := &RawUnityObjectService{}
	jsonPath := meshPath + ".json"
	if err := service.ConvertRawUnityObjectToJson(TestConversionContext, meshPath, jsonPath, TestConversionMaxOutput); err != nil {
		t.Fatalf("ConvertRawUnityObjectToJson: %v", err)
	}
	document, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(document), `"Infinity"`) || !strings.Contains(string(document), `"-Infinity"`) {
		t.Fatal("official Mesh editing JSON does not carry the empty MinMaxAABB sentinel")
	}
	if err := service.ConvertJsonToRawUnityObject(TestConversionContext, jsonPath, meshPath, TestConversionMaxOutput); err != nil {
		t.Fatalf("ConvertJsonToRawUnityObject: %v", err)
	}
	after, err := os.ReadFile(meshPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("round trip changed the native Mesh: %d bytes became %d bytes", len(before), len(after))
	}
}

// sameFloatBits 按 IEEE 位模式比较浮点值，使 NaN 与自身相等
// sameFloatBits compares floating values by IEEE bit pattern so that NaN equals itself
func sameFloatBits(want interface{}, got interface{}) bool {
	switch typed := want.(type) {
	case float32:
		other, ok := got.(float32)
		return ok && math.Float32bits(typed) == math.Float32bits(other)
	case float64:
		other, ok := got.(float64)
		return ok && math.Float64bits(typed) == math.Float64bits(other)
	default:
		return reflect.DeepEqual(want, got)
	}
}

func nativeUnityServiceTestObject(t *testing.T, classID int32, name string, custom int64) *aba.NativeUnityObject {
	t.Helper()
	var stringBuffer []byte
	stringOffset := func(value string) uint32 {
		offset := uint32(len(stringBuffer))
		stringBuffer = append(stringBuffer, value...)
		stringBuffer = append(stringBuffer, 0)
		return offset
	}
	tree := aba.TypeTreeType{
		TypeId:          classID,
		ScriptTypeIndex: -1,
		Nodes: []aba.TypeTreeNode{
			{Version: 1, Level: 0, TypeStrOff: stringOffset("Material"), NameStrOff: stringOffset("Base"), ByteSize: -1},
			{Version: 1, Level: 1, TypeStrOff: stringOffset("string"), NameStrOff: stringOffset("m_Name"), ByteSize: -1, MetaFlags: 0x4000},
			{Version: 1, Level: 1, TypeStrOff: stringOffset("int"), NameStrOff: stringOffset("m_Custom"), ByteSize: 4},
		},
		StringBuffer: stringBuffer,
	}
	object := &aba.NativeUnityObject{ClassID: classID, TypeTree: tree}
	value := &aba.TypeTreeValue{
		TypeName: "Material",
		Name:     "Base",
		Children: []*aba.TypeTreeValue{
			{TypeName: "string", Name: "m_Name", Value: name},
			{TypeName: "int", Name: "m_Custom", Value: custom},
		},
	}
	var err error
	object.Data, err = object.EncodeValue(value)
	if err != nil {
		t.Fatal(err)
	}
	return object
}

func nativeUnityAudioServiceTestObject(t *testing.T, audioData []byte) *aba.NativeUnityObject {
	t.Helper()
	var stringBuffer []byte
	stringOffset := func(value string) uint32 {
		offset := uint32(len(stringBuffer))
		stringBuffer = append(stringBuffer, value...)
		stringBuffer = append(stringBuffer, 0)
		return offset
	}
	tree := aba.TypeTreeType{
		TypeId:          aba.ClassIDAudioClip,
		ScriptTypeIndex: -1,
		Nodes: []aba.TypeTreeNode{
			{Level: 0, TypeStrOff: stringOffset("AudioClip"), NameStrOff: stringOffset("Base"), ByteSize: -1},
			{Level: 1, TypeStrOff: stringOffset("string"), NameStrOff: stringOffset("m_Name"), ByteSize: -1, MetaFlags: 0x4000},
			{Level: 1, TypeStrOff: stringOffset("StreamedResource"), NameStrOff: stringOffset("m_Resource"), ByteSize: -1},
			{Level: 2, TypeStrOff: stringOffset("string"), NameStrOff: stringOffset("m_Source"), ByteSize: -1, MetaFlags: 0x4000},
			{Level: 2, TypeStrOff: stringOffset("UInt64"), NameStrOff: stringOffset("m_Offset"), ByteSize: 8},
			{Level: 2, TypeStrOff: stringOffset("UInt64"), NameStrOff: stringOffset("m_Size"), ByteSize: 8},
		},
		StringBuffer: stringBuffer,
	}
	root := &aba.TypeTreeValue{
		TypeName: "AudioClip",
		Name:     "Base",
		Children: []*aba.TypeTreeValue{
			{TypeName: "string", Name: "m_Name", Value: "sample"},
			{TypeName: "StreamedResource", Name: "m_Resource", Children: []*aba.TypeTreeValue{
				{TypeName: "string", Name: "m_Source", Value: ""},
				{TypeName: "UInt64", Name: "m_Offset", Value: uint64(0)},
				{TypeName: "UInt64", Name: "m_Size", Value: uint64(len(audioData))},
			}},
		},
	}
	object := &aba.NativeUnityObject{ClassID: aba.ClassIDAudioClip, TypeTree: tree}
	var err error
	object.Data, err = object.EncodeValueWithTrailingData(root, audioData)
	if err != nil {
		t.Fatal(err)
	}
	return object
}

func typeTreeJSONChild(value *TypeTreeJSONValue, name string) *TypeTreeJSONValue {
	if value == nil {
		return nil
	}
	for _, child := range value.Children {
		if child != nil && child.Name == name {
			return child
		}
	}
	return nil
}

func mustReadServiceFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
