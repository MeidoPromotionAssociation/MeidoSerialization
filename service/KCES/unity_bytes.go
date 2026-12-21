package KCES

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MeidoPromotionAssociation/MeidoSerialization/v2/serialization/KCES/aba"
)

// NativeUnityObjectExtension 是本库为独立 Unity 对象追加的文件扩展名
// NativeUnityObjectExtension is the file extension appended by the library for standalone Unity objects
const NativeUnityObjectExtension = ".mskces"

// unityObjectTypeSuffix 返回独立对象文件名中使用的类型提示
// unityObjectTypeSuffix returns the type hint used in standalone object filenames
func unityObjectTypeSuffix(classID int32) string {
	name := unityClassName(classID)
	if strings.HasPrefix(name, "Type_") {
		return ".unknown"
	}
	return "." + strings.ToLower(name)
}

// unityGameResourceSuffixes 是独立 Unity 对象使用的游戏资源扩展名
// unityGameResourceSuffixes lists game resource extensions used by standalone Unity objects
var unityGameResourceSuffixes = []string{".tex", ".mmesh", ".mesh", ".anm", ".partsatlas", ".partsassets"}

// isUnityGameResourceSuffix 判断扩展名是否需要保留在游戏加载名中
// isUnityGameResourceSuffix reports whether an extension belongs to the game load name
func isUnityGameResourceSuffix(ext string) bool {
	return slices.Contains(unityGameResourceSuffixes, strings.ToLower(ext))
}

// unityObjectTypeSuffixes 列出不属于游戏资源名的类型提示
// unityObjectTypeSuffixes lists type hints that are separate from the game resource name
var unityObjectTypeSuffixes = []string{
	".texture2d", ".sprite", ".spriteatlas", ".animationclip", ".gameobject", ".transform",
	".material", ".meshrenderer", ".meshfilter", ".shader", ".audioclip", ".cubemap",
	".animatorcontroller", ".animatoroverridecontroller", ".animator", ".monobehaviour",
	".monoscript", ".font", ".unknown",
}

// isUnityObjectTypeSuffix 判断小写扩展名是否为工具添加的类型提示
// isUnityObjectTypeSuffix reports whether a lowercase extension is a tool-generated type hint
func isUnityObjectTypeSuffix(ext string) bool {
	return slices.Contains(unityObjectTypeSuffixes, ext)
}

// NativeUnityObjectSuffixes 返回独立对象转换器接受的文件后缀
// NativeUnityObjectSuffixes returns the filename suffixes accepted by the standalone object converter
func NativeUnityObjectSuffixes() []string {
	return slices.Concat([]string{NativeUnityObjectExtension}, unityGameResourceSuffixes, unityObjectTypeSuffixes)
}

// NativeUnityMediaBasePath 移除媒体对象的文件后缀，保留名称中的其他点号
// NativeUnityMediaBasePath removes the media object suffix and preserves other dots in the name
func NativeUnityMediaBasePath(path string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	if strings.EqualFold(ext, NativeUnityObjectExtension) && isUnityObjectTypeSuffix(strings.ToLower(filepath.Ext(base))) {
		return strings.TrimSuffix(base, filepath.Ext(base))
	}
	return base
}

// NativeUnityObjectJSONFormat 是可编辑自描述 Unity 对象 JSON 的格式标识
// NativeUnityObjectJSONFormat is the format marker for editable self-describing Unity object JSON
const NativeUnityObjectJSONFormat = "kces-unity-native-object"

// RawUnityObjectEnvelope 是 MSKCESO1 Unity 对象的 JSON 编辑封套 / RawUnityObjectEnvelope is the JSON editing envelope for an MSKCESO1 Unity object
type RawUnityObjectEnvelope struct {
	Format             string                    `json:"format"`                       // 封套格式标识 / Envelope format marker
	ClassID            int32                     `json:"classId"`                      // Unity ClassID / Unity ClassID
	TypeName           string                    `json:"typeName,omitempty"`           // Unity 类型名 / Unity type name
	Kind               string                    `json:"kind,omitempty"`               // 打包时使用的资源 kind / Asset kind used during packing
	Name               string                    `json:"name,omitempty"`               // 对象内部名称 / Internal object name
	ReadOnly           bool                      `json:"readOnly,omitempty"`           // TypeTree 值是否仅供查看 / Whether the TypeTree value is read-only
	SchemaBase64       string                    `json:"schemaBase64,omitempty"`       // 不含正文的独立对象头与完整 TypeTree / Standalone object header and complete TypeTree without payload data
	ResourceDataBase64 string                    `json:"resourceDataBase64,omitempty"` // AudioClip 内联音频载荷 / Inline AudioClip payload data
	TypeTree           *RawUnityTypeTreeEnvelope `json:"typeTree"`                     // TypeTree 解码值视图 / Decoded TypeTree value view
}

// RawUnityObjectService 提供 MSKCESO1 Unity 对象与 JSON 封套之间的转换服务 / RawUnityObjectService converts MSKCESO1 Unity objects and JSON envelopes
type RawUnityObjectService struct{}

// IsKCESRawUnityBytesFile 判断路径是否为带 MSKCESO1 头的 KCES Unity 对象文件
// IsKCESRawUnityBytesFile reports whether a path is a KCES Unity object file with an MSKCESO1 header
func IsKCESRawUnityBytesFile(path string) bool {
	_, err := readNativeUnityObjectFileHeader(path)
	return err == nil
}

// IsKCESRawUnityBytesJSONFile 判断路径是否为 MSKCESO1 对象的 JSON 封套
// IsKCESRawUnityBytesJSONFile reports whether a path names a JSON envelope for an MSKCESO1 object
func IsKCESRawUnityBytesJSONFile(path string) bool {
	lower := strings.ToLower(path)
	if !strings.HasSuffix(lower, ".json") || strings.HasSuffix(lower, ".bytes.json") {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var header struct {
		Format string `json:"format"`
	}
	if err := json.Unmarshal(trimJSONUTF8BOM(data), &header); err != nil {
		return false
	}
	return header.Format == NativeUnityObjectJSONFormat
}

// ConvertRawUnityObjectToJson 将 MSKCESO1 对象转换为 JSON 封套
// ConvertRawUnityObjectToJson converts an MSKCESO1 object into a JSON envelope
func (s *RawUnityObjectService) ConvertRawUnityObjectToJson(ctx context.Context, inputPath string, outputPath string, maxOutputBytes int64) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	envelope, err := s.ReadRawUnityObjectFile(inputPath)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal KCES raw Unity object json: %w", err)
	}
	data = append(data, '\n')
	budget, err := newRawUnityConversionBudget(ctx, maxOutputBytes)
	if err != nil {
		return err
	}
	return budget.WriteFile(outputPath, data)
}

// ConvertJsonToRawUnityObject 将编辑 JSON 封套转换回 MSKCESO1 对象
// ConvertJsonToRawUnityObject converts an editing JSON envelope back into an MSKCESO1 object
func (s *RawUnityObjectService) ConvertJsonToRawUnityObject(ctx context.Context, inputPath string, outputPath string, maxOutputBytes int64) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read %q: %w", inputPath, err)
	}
	if strings.HasSuffix(strings.ToLower(inputPath), ".bytes.json") || strings.EqualFold(filepath.Ext(outputPath), ".bytes") {
		return fmt.Errorf("invalid standalone Unity object path %q or %q", inputPath, outputPath)
	}
	_, nativeData, err := decodeNativeUnityObjectEditingJSON(data)
	if err != nil {
		return fmt.Errorf("parse KCES native Unity object json: %w", err)
	}
	budget, err := newRawUnityConversionBudget(ctx, maxOutputBytes)
	if err != nil {
		return err
	}
	if err := budget.WriteFile(outputPath, nativeData); err != nil {
		return fmt.Errorf("write %q: %w", outputPath, err)
	}
	return nil
}

// rawUnityConversionBudget 记录一次 Unity 对象转换的剩余输出字节数 / rawUnityConversionBudget tracks the remaining output bytes for one Unity object conversion
type rawUnityConversionBudget struct {
	Context   context.Context // 转换上下文 / Conversion context
	Remaining int64           // 剩余可写字节数 / Remaining writable bytes
}

// newRawUnityConversionBudget 创建 Unity 对象转换的输出预算
// newRawUnityConversionBudget creates an output budget for one Unity object conversion
func newRawUnityConversionBudget(ctx context.Context, maxOutputBytes int64) (*rawUnityConversionBudget, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if maxOutputBytes <= 0 {
		return nil, fmt.Errorf("positive raw Unity conversion output limit is required")
	}
	return &rawUnityConversionBudget{Context: ctx, Remaining: maxOutputBytes}, nil
}

// WriteFile 在共享预算内直接写入一个 Unity 对象转换输出
// WriteFile directly writes one Unity object conversion output within the shared budget
func (b *rawUnityConversionBudget) WriteFile(path string, data []byte) error {
	if b == nil {
		return fmt.Errorf("raw Unity conversion output budget is nil")
	}
	if b.Context != nil {
		if err := b.Context.Err(); err != nil {
			return err
		}
	}
	dataSize := int64(len(data))
	if dataSize > b.Remaining {
		return fmt.Errorf("%w: raw Unity conversion output needs %d bytes but only %d remain", ErrConversionOutputLimitExceeded, dataSize, b.Remaining)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write raw Unity conversion output %q: %w", path, err)
	}
	b.Remaining -= dataSize
	if b.Context != nil {
		return b.Context.Err()
	}
	return nil
}

// parseNativeUnityObjectJSON 校验独立对象和内嵌 TypeTree 的格式标识与类型
// parseNativeUnityObjectJSON validates the format markers and class of the object and its embedded TypeTree
func parseNativeUnityObjectJSON(data []byte) (*RawUnityObjectEnvelope, error) {
	var envelope RawUnityObjectEnvelope
	if err := decodeStrictJSON(data, &envelope, "KCES native Unity object JSON"); err != nil {
		return nil, err
	}
	if envelope.Format != NativeUnityObjectJSONFormat {
		return nil, fmt.Errorf("unsupported native Unity object JSON format %q", envelope.Format)
	}
	if envelope.TypeTree == nil || envelope.TypeTree.Value == nil {
		return nil, fmt.Errorf("native Unity object JSON has no TypeTree value")
	}
	if envelope.ClassID <= 0 || envelope.TypeTree.Format != RawUnityTypeTreeFormat || envelope.TypeTree.ClassID != envelope.ClassID {
		return nil, fmt.Errorf("native Unity object TypeTree header does not match ClassID %d", envelope.ClassID)
	}
	if !envelope.ReadOnly && envelope.SchemaBase64 == "" {
		return nil, fmt.Errorf("native Unity object JSON has no schemaBase64")
	}
	return &envelope, nil
}

// decodeNativeUnityObjectEditingJSON 解码独立 Unity 对象 JSON 并按内嵌 TypeTree 重编码修改后的值
// decodeNativeUnityObjectEditingJSON decodes standalone Unity object JSON and re-encodes modified values using the embedded TypeTree
func decodeNativeUnityObjectEditingJSON(data []byte) (*RawUnityObjectEnvelope, []byte, error) {
	envelope, err := parseNativeUnityObjectJSON(data)
	if err != nil {
		return nil, nil, err
	}
	if envelope.ReadOnly || !isEditableNativeUnityClassID(envelope.ClassID) {
		return nil, nil, fmt.Errorf("ClassID %d TypeTree JSON is read-only", envelope.ClassID)
	}
	schemaData, err := base64.StdEncoding.DecodeString(envelope.SchemaBase64)
	if err != nil {
		return nil, nil, fmt.Errorf("decode schemaBase64: %w", err)
	}
	object, err := aba.ReadNativeUnityObject(schemaData)
	if err != nil {
		return nil, nil, fmt.Errorf("decode embedded native Unity object schema: %w", err)
	}
	if object.ClassID != envelope.ClassID {
		return nil, nil, fmt.Errorf("JSON ClassID %d does not match embedded schema ClassID %d", envelope.ClassID, object.ClassID)
	}
	root, err := editableTypeTreeValueFromJSON(envelope.TypeTree.Value)
	if err != nil {
		return nil, nil, fmt.Errorf("decode editable TypeTree value: %w", err)
	}
	var trailing []byte
	if envelope.ClassID == aba.ClassIDAudioClip {
		trailing, err = base64.StdEncoding.DecodeString(envelope.ResourceDataBase64)
		if err != nil {
			return nil, nil, fmt.Errorf("decode resourceDataBase64: %w", err)
		}
		if err := setEditableAudioResourceData(root, uint64(len(trailing))); err != nil {
			return nil, nil, err
		}
	} else if envelope.ResourceDataBase64 != "" {
		return nil, nil, fmt.Errorf("ClassID %d cannot contain resourceDataBase64", envelope.ClassID)
	}
	object.Data, err = object.EncodeValueWithTrailingData(root, trailing)
	if err != nil {
		return nil, nil, fmt.Errorf("encode edited ClassID %d object: %w", envelope.ClassID, err)
	}
	nativeData, err := aba.EncodeNativeUnityObject(object)
	if err != nil {
		return nil, nil, err
	}
	return envelope, nativeData, nil
}

// isEditableNativeUnityClassID 判断指定 ClassID 是否属于已承诺可修改并重编码的原生对象类型
// isEditableNativeUnityClassID reports whether a ClassID belongs to the native object types promised for modification and re-encoding
func isEditableNativeUnityClassID(classID int32) bool {
	switch classID {
	case aba.ClassIDMesh,
		aba.ClassIDTexture2D,
		aba.ClassIDSprite,
		aba.ClassIDSpriteAtlas,
		aba.ClassIDAnimationClip,
		aba.ClassIDMaterial,
		aba.ClassIDAudioClip,
		aba.ClassIDMonoBehaviour:
		return true
	default:
		return false
	}
}

// ReadRawUnityObjectFile 从 MSKCESO1 文件头读取类型并根据内嵌 TypeTree 构建 JSON 封套
// ReadRawUnityObjectFile reads the class from the MSKCESO1 header and builds a JSON envelope from the embedded TypeTree
func (s *RawUnityObjectService) ReadRawUnityObjectFile(path string) (*RawUnityObjectEnvelope, error) {
	data, err := readNativeUnityObjectData(path)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", path, err)
	}
	object, err := aba.ReadNativeUnityObject(data)
	if err != nil {
		return nil, fmt.Errorf("read MSKCESO1 Unity object %q: %w", path, err)
	}
	kind, ok := unityRawKindForClassID(object.ClassID)
	if !ok {
		return nil, fmt.Errorf("unsupported Unity ClassID %d in %q", object.ClassID, path)
	}
	classID := object.ClassID
	if dirKind, ok := unityRawKindForPackPath(path); ok && isNativeUnityObjectPackPath(path, dirKind) {
		if expected, ok := unityRawClassIDForKind(dirKind); ok && expected != classID {
			return nil, fmt.Errorf("native Unity object %q contains ClassID %d but its path requires ClassID %d", path, classID, expected)
		}
	}
	root, _, err := object.DecodeValueAndTrailingData()
	if err != nil {
		return nil, fmt.Errorf("decode native Unity object %q: %w", path, err)
	}
	name := inferAssetNameForPack(path)
	if fieldName, ok := root.Field("m_Name").String(); ok && fieldName != "" {
		name = fieldName
	}
	readOnly := !isEditableNativeUnityClassID(classID)
	var typeTreeValue *TypeTreeJSONValue
	var schemaBase64 string
	var resourceDataBase64 string
	if readOnly {
		typeTreeValue = typeTreeJSONValue(root)
	} else {
		typeTreeValue = editableTypeTreeJSONValue(root)
		schemaObject := *object
		schemaObject.Data = nil
		schema, err := aba.EncodeNativeUnityObject(&schemaObject)
		if err != nil {
			return nil, fmt.Errorf("encode native Unity object schema: %w", err)
		}
		schemaBase64 = base64.StdEncoding.EncodeToString(schema)
		if classID == aba.ClassIDAudioClip {
			resourceData, err := object.AudioData()
			if err != nil {
				return nil, fmt.Errorf("read native AudioClip payload: %w", err)
			}
			resourceDataBase64 = base64.StdEncoding.EncodeToString(resourceData)
		}
	}
	return &RawUnityObjectEnvelope{
		Format:             NativeUnityObjectJSONFormat,
		ClassID:            classID,
		TypeName:           unityClassName(classID),
		Kind:               kind,
		Name:               name,
		ReadOnly:           readOnly,
		SchemaBase64:       schemaBase64,
		ResourceDataBase64: resourceDataBase64,
		TypeTree: &RawUnityTypeTreeEnvelope{
			Format:   RawUnityTypeTreeFormat,
			ClassID:  classID,
			TypeName: unityClassName(classID),
			Name:     name,
			Value:    typeTreeValue,
		},
	}, nil
}

// setEditableAudioResourceData 将 AudioClip 资源描述改为确定长度的内联载荷
// setEditableAudioResourceData changes an AudioClip resource descriptor to an inline payload with a known length
func setEditableAudioResourceData(root *aba.TypeTreeValue, size uint64) error {
	if root == nil {
		return fmt.Errorf("nil AudioClip TypeTree value")
	}
	resource := root.Field("m_Resource")
	if resource == nil {
		return fmt.Errorf("AudioClip TypeTree value has no m_Resource field")
	}
	if source := firstEditableTypeTreeField(resource, "m_Source", "source", "path"); source != nil {
		source.Value = ""
	}
	if offset := firstEditableTypeTreeField(resource, "m_Offset", "offset"); offset != nil {
		offset.Value = uint64(0)
	}
	sizeField := firstEditableTypeTreeField(resource, "m_Size", "size")
	if sizeField == nil {
		return fmt.Errorf("AudioClip m_Resource has no size field")
	}
	sizeField.Value = size
	return nil
}

// firstEditableTypeTreeField 返回首个存在的直接字段
// firstEditableTypeTreeField returns the first existing direct field
func firstEditableTypeTreeField(parent *aba.TypeTreeValue, names ...string) *aba.TypeTreeValue {
	for _, name := range names {
		if field := parent.Field(name); field != nil {
			return field
		}
	}
	return nil
}

// unityClassName 返回已知 Unity ClassID 对应的类型名称
// unityClassName returns the type name for a known Unity ClassID
func unityClassName(classID int32) string {
	switch classID {
	case aba.ClassIDGameObject:
		return "GameObject"
	case aba.ClassIDTransform:
		return "Transform"
	case aba.ClassIDMaterial:
		return "Material"
	case aba.ClassIDMeshRenderer:
		return "MeshRenderer"
	case aba.ClassIDTexture2D:
		return "Texture2D"
	case aba.ClassIDMeshFilter:
		return "MeshFilter"
	case aba.ClassIDMesh:
		return "Mesh"
	case aba.ClassIDShader:
		return "Shader"
	case aba.ClassIDTextAsset:
		return "TextAsset"
	case aba.ClassIDAnimationClip:
		return "AnimationClip"
	case aba.ClassIDAudioClip:
		return "AudioClip"
	case aba.ClassIDCubemap:
		return "Cubemap"
	case aba.ClassIDAnimatorController:
		return "AnimatorController"
	case aba.ClassIDAnimator:
		return "Animator"
	case aba.ClassIDMonoBehaviour:
		return "MonoBehaviour"
	case aba.ClassIDMonoScript:
		return "MonoScript"
	case aba.ClassIDFont:
		return "Font"
	case aba.ClassIDAssetBundle:
		return "AssetBundle"
	case aba.ClassIDSprite:
		return "Sprite"
	case aba.ClassIDAnimatorOverrideController:
		return "AnimatorOverrideController"
	case aba.ClassIDSpriteAtlas:
		return "SpriteAtlas"
	default:
		return fmt.Sprintf("Type_%d", classID)
	}
}
