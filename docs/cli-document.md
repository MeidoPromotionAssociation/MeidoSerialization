[English](#english) | [简体中文](#简体中文) | [日本語](#日本語)

# English

# MeidoSerialization CLI

MeidoSerialization CLI exposes the repository's COM3D2/CM3D2 and KCES serializers as ordinary file commands, a versioned
protobuf/gRPC service, and an MCP stdio server. It can convert one file or recursively process a directory. For the
complete format matrix, see the [main README](../README.md#supported-formats).

Converted JSON may be compact or formatted depending on the source format. Whitespace is not part of the editing
contract, so a JSON formatter may be used for readability. Files produced by this CLI can also be opened by
[COM3D2 MOD EDITOR V2](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR) where that editor supports the
format.

## Download and requirements

- Download a prebuilt executable
  from [GitHub Releases](https://github.com/MeidoPromotionAssociation/MeidoSerialization/releases)
- Building from source requires Go 1.26.5 or later, matching `../go.mod`
- COM3D2 TEX/image conversion requires ImageMagick 7 or later, with `magick` available on `PATH`

All examples below use PowerShell and assume `../MeidoSerialization.exe` is available in the current directory or on
`PATH`. Prefix it with `.\` when PowerShell requires an explicit current-directory path.

## Start here

### Common conversions

```powershell
# Native game file -> adjacent editing JSON
MeidoSerialization.exe convert2json .\example.menu
# Output: .\example.menu.json

# Editing JSON -> adjacent native game file
MeidoSerialization.exe convert2mod .\example.menu.json
# Output: .\example.menu

# Let the CLI choose the direction
MeidoSerialization.exe convert .\example.menu
MeidoSerialization.exe convert .\example.menu.json

# Identify a file before changing it
MeidoSerialization.exe determine --strict .\unknown_file
```

The conversion commands normally write next to the input and may replace an existing file with the derived output name.
Keep a backup when editing valuable game data.

A complete, low-risk editing round trip looks like this:

```powershell
# 1. Back up the native file
Copy-Item .\body.menu .\body.menu.bak

# 2. Confirm what the CLI detects
MeidoSerialization.exe determine --strict .\body.menu

# 3. Create editing JSON
MeidoSerialization.exe convert2json .\body.menu

# 4. Change body.menu.json with an editor you trust
notepad .\body.menu.json

# 5. Encode it back; the default output is body.menu
MeidoSerialization.exe convert2mod .\body.menu.json
```

| Input example          | Command             | Default output                                                    |
|------------------------|---------------------|-------------------------------------------------------------------|
| `example.menu`         | `convert2json`      | `example.menu.json`                                               |
| `example.menu.json`    | `convert2mod`       | `example.menu`                                                    |
| `texture.tex`          | `convert2image`     | `texture.png`                                                     |
| `image.png`            | `convert2tex`       | `image.tex`                                                       |
| `Texture2D\my_tex.png` | `convert2texture2d` | native KCES `my_tex.tex`                                          |
| `body.mmesh`           | `convert2gltf`      | `body.glb`                                                        |
| `dress.model`          | `convert2gltf`      | `dress.glb` with the skeleton, skin, and morphs from its `.mmesh` |
| `dress.glb`            | `gltf2model`        | `dress.model` and `dress.mmesh`                                   |
| `voice.audioclip.mskces`      | `convert2audio`     | `voice.ogg`, `.wav`, or `.fsb` according to its signature         |
| `table.nei`            | `convert2csv`       | `table.csv`                                                       |
| `table.csv`            | `convert2nei`       | `table.nei`                                                       |
| `example.arc`          | `unpackArc`         | `example.arc_unpacked\`                                           |
| `example.ct`           | `convert`           | `example.ct.json`                                                 |
| `example.aba`          | `unpackAba`         | `example.aba_unpacked\`                                           |
| `example.aba`          | `genCt`             | `example.ct`                                                      |

`convert2gltf` on a `.mmesh` exports geometry alone. Whenever a `.model` references the mesh, convert that
`.model` instead: it loads the `.mmesh` automatically and adds the skeleton, bone weights, morph targets, and
material names that a `.mmesh` does not store. See
[KCES Model, Mesh, AnimationClip, and AudioClip](#kces-model-mesh-animationclip-and-audioclip).

A `.undressdat` and the `.undresspdat` of the same name are one unit: the game reads both and aborts the whole
undress setup when either is missing, so the garment loads without any peel behavior at all. Converting or
packing one half alone prints a reminder.

### Batch conversion

Pass a directory instead of a file to process matching files recursively:

```powershell
# Convert every supported native editing format below the directory
MeidoSerialization.exe convert2json .\mods

# Convert only native KCES .dbconf files
MeidoSerialization.exe convert2json --type dbconf .\mods

# Convert only .menu editing JSON files back to native
MeidoSerialization.exe convert2mod --type menu.json .\editing

# Inspect every recognized file using content-based filtering
MeidoSerialization.exe determine --strict .\mods
```

Most dedicated directory commands use a worker pool. A bad file is printed as an error while the remaining files
continue, and the command exits non-zero once the batch is done, so a failed batch cannot pass as a successful one.
The generic `convert` command processes directories sequentially and is more convenient for mixed input, but slower
than the dedicated commands.

A directory holding a native file next to the image or CSV derived from it is expected to have both overwritten, which
is the point of a bidirectional command: `convert` writes each file back in the format of the file it replaces, so a
`.png` and a `.tex` sharing a base name converge into one consistent set instead of destroying each other, and every
native Texture2D sharing that base name receives the same content. The same holds for `.nei` and `.csv`, and for
`.menu` and `.menu.json`. The one that sorts first supplies the content, so if the two have drifted apart, the changes
on the other side are lost. Keep a backup.

Inside a directory, `convert` narrows image candidates down by file suffix before asking ImageMagick, so it does not
start ImageMagick for every file. A file whose suffix looks like an image but that ImageMagick cannot read counts as
not being an image and is skipped instead of failing the batch. A single file is decided by ImageMagick alone, and
`--type image` makes a directory exhaustive.

## File conversion commands

### Native formats and editing JSON

| Command                            | Purpose                                                                           |
|------------------------------------|-----------------------------------------------------------------------------------|
| `convert2json <file-or-directory>` | Convert supported COM3D2/KCES native data to adjacent editing JSON                |
| `convert2mod <file-or-directory>`  | Remove the final `.json` suffix and encode editing JSON back to the native format |
| `convert <file-or-directory>`      | Auto-select native ↔ JSON, TEX ↔ image, NEI ↔ CSV, or unpack a single ARC         |
| `determine <file-or-directory>`    | Report game, file type, representation, signature, version, and size              |

Examples:

```powershell
# COM3D2
MeidoSerialization.exe convert2json .\body.menu
MeidoSerialization.exe convert2json .\body.mate
MeidoSerialization.exe convert2mod .\body.mate.json

# KCES parts and physics/collider payloads
MeidoSerialization.exe convert2json .\parts\hair.menuassets
MeidoSerialization.exe convert2json .\physics\default_hairf.dbconf
MeidoSerialization.exe convert2mod .\physics\default_hairf.dbconf.json

# KCES containers and state files
MeidoSerialization.exe convert2json .\character.perset
MeidoSerialization.exe convert2json .\system.dat
MeidoSerialization.exe convert2json .\catalog.ct

# Standalone native Unity object; the file's embedded TypeTree is preserved by the JSON envelope
MeidoSerialization.exe convert2json .\Texture2D\body.tex
MeidoSerialization.exe convert2mod .\Texture2D\body.tex.json
```

Use `convert2image` for COM3D2 TEX images and `unpackAba` for `.aba` archives. The
generic `convert` unpacks `.arc` files as well, but `unpackArc` processes them concurrently and is faster for a large
batch.

### Images and COM3D2 TEX

```powershell
# COM3D2 TEX -> PNG (default)
MeidoSerialization.exe convert2image .\texture.tex

# COM3D2 TEX -> any ImageMagick-supported output format
MeidoSerialization.exe convert2image .\texture.tex --format webp

# Native KCES Texture2D -> PNG or DDS
# PNG is upright; DDS passes the Unity block payload through unchanged and stays bottom-up
MeidoSerialization.exe convert2image .\Texture2D\body.tex --format png
MeidoSerialization.exe convert2image .\Texture2D\body.tex --format dds

# Native KCES Sprite -> PNG only
MeidoSerialization.exe convert2image .\Sprite\icon.tex --format png

# Image -> COM3D2 TEX, preserving PNG payload by default
MeidoSerialization.exe convert2tex .\texture.png

# Image -> TEX with DXT compression; --compress disables force-PNG automatically
MeidoSerialization.exe convert2tex .\texture.png --compress

# PNG or JPEG -> native KCES Texture2D (rebuilt as inline RGBA32)
MeidoSerialization.exe convert2texture2d .\my_texture.png

# Same, but force the full mip chain down to 1x1
MeidoSerialization.exe convert2texture2d .\my_texture.png --mipmap full

# Same, but write DXT1 or DXT5 instead of uncompressed RGBA32
MeidoSerialization.exe convert2texture2d .\my_texture.png --compress
```

`convert2tex` writes TEX version 1010 unless a valid sibling `.uv.csv` supplies version-1011 atlas rectangles. See
the [TEX 1011 FAQ](../README.md#about-version-1011-of-the-tex-file). `--forcePng=false` can be used explicitly;
`--compress` takes precedence.

For image export, the CLI distinguishes COM3D2 TEX, KCES Texture2D and KCES Sprite files with the `.tex` extension by content.
`convert2tex` writes COM3D2 TEX and `convert2texture2d` rebuilds KCES Texture2D. For PNG or JPEG input, `convert`
updates matching Texture2D files and defaults to COM3D2 TEX when no matching file exists. It skips Sprite previews
to protect the original Sprite. To change a Sprite's appearance, edit the Texture2D it references.

`--mipmap` controls the mip chain of the rebuilt texture. `auto` is the default and probes the level count declared
by the file being overwritten, `none` forces a single level, and `full` generates the chain down to 1x1. Anything
`auto` cannot probe, whether the target is missing, unreadable, or unparseable, is treated as a single level. The
chain is always regenerated from the edited pixels with a box filter, because the original levels describe the
pre-edit image and would be wrong once the base level changes. A level count larger than the new pixel dimensions
allow is clamped to that limit. The generic `convert` command always uses `auto`.

`--compress` writes DXT1 or DXT5 instead of uncompressed RGBA32, choosing DXT5 when the image has partial
transparency and DXT1 otherwise. Both paths generate the mip chain with the same rules, so turning compression on
or off does not change the mip content.

#### Editing a Sprite

`convert2image` is one-way for Sprite because a Sprite object stores no pixels, and there is no image-to-Sprite
command. Unpacking splits the three Unity objects into separate files:

| File                          | Unity object            | Contents                                                         |
|-------------------------------|-------------------------|------------------------------------------------------------------|
| `Sprite\icon.tex`          | Sprite (213)            | rect, pivot, border, render-data key, render mesh, physics shape |
| `SpriteAtlas\pack.partsatlas` | SpriteAtlas (687078895) | `m_RenderDataMap`, the position of every sprite inside the atlas |
| `Texture2D\sactx-*.texture2d.mskces` | Texture2D (28)          | the pixels                                                       |

To change how a Sprite looks, edit the Texture2D it resolves to and repack. The `Sprite/*.tex` and `.partsatlas` files
are copied through byte for byte, so the sprite metadata and the atlas mapping survive unchanged:

```powershell
MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files
MeidoSerialization.exe convert2image .\aba_files\Texture2D\sactx-0-512x512-BC7-pack.partsatlas-05ad4a72.texture2d.mskces
# edit the PNG in place, keeping both the file name and the pixel dimensions
MeidoSerialization.exe convert2texture2d .\aba_files\Texture2D\sactx-0-512x512-BC7-pack.partsatlas-05ad4a72.png
MeidoSerialization.exe packAba .\aba_files -o my_mod
```

Four constraints apply:

- **Keep the file name.** PathIDs are hashed from the canonical file path, so the PPtr from the atlas to its
  texture resolves by name alone. `convert2texture2d` overwrites an existing `.tex` or `.texture2d.mskces` with the same
  base name for exactly this reason; creating a differently named file breaks the reference.
- **Keep the pixel dimensions.** Every `textureRect` in the atlas is stored in absolute pixels, so resizing the
  texture misplaces every sprite packed into it.
- **An atlas texture is shared.** One atlas commonly backs hundreds or thousands of sprites, so edit only the
  region belonging to the sprite you want to change.
- **Compression is lossy and BC7 cannot be written back.** `--compress` produces DXT1 or DXT5, which is a
  quality drop from BC7. `convert2texture2d` cannot emit BC7 at all, because ImageMagick has no BC7 encoder and
  the Go ecosystem has no usable BC7 library. A BC7 atlas therefore has two options, uncompressed RGBA32 that
  grows it roughly fourfold, or DXT5 that stays close to the original size at lower quality. Neither loses
  mipmaps: the default `--mipmap auto` keeps the level count of the file being overwritten, and every official
  atlas texture ships with `m_MipCount` 1, so it has no mipmaps to begin with. Textures that do carry a chain,
  such as the DXT1 and DXT5 backgrounds, keep their level count and get it regenerated from the edited pixels.

A Sprite that references a Texture2D directly instead of an atlas follows the same rules, minus the sharing
concern. The editing PNG can stay in the directory; `packAba` recognizes it as a derived file and skips it.

### KCES Model, Mesh, AnimationClip, and AudioClip

These commands operate on KCES `.model` files and standalone native Unity object files with an embedded TypeTree,
typically extracted from an ABA by this library:

```powershell
# Model plus its referenced .mmesh -> complete skinned binary glTF 2.0 (default)
# The skeleton, bone weights, morph targets, and material names are included, and
# KCES-only fields are stored in the kcesModel extras for the reverse conversion
MeidoSerialization.exe convert2gltf .\TextAsset\dress.model

# glTF or GLB -> KCES .model and .mmesh (a Blender export works when it has one triangle mesh)
MeidoSerialization.exe gltf2model .\dress.glb -o .\out

# Standalone Mesh or AnimationClip -> binary glTF 2.0 (default)
# A .mmesh carries geometry alone; convert the .model above whenever one references this mesh
MeidoSerialization.exe convert2gltf .\Mesh\body.mmesh
MeidoSerialization.exe convert2gltf .\dance.anm

# JSON glTF with an embedded data URI
MeidoSerialization.exe convert2gltf .\Mesh\body.mmesh --format gltf

# Extract inline encoded AudioClip data without transcoding
MeidoSerialization.exe convert2audio .\AudioClip\voice.audioclip.mskces

# Batch-export all matching objects below a directory
MeidoSerialization.exe convert2gltf .\unpacked
MeidoSerialization.exe convert2audio .\unpacked
```

Model conversion is bidirectional:

convert2gltf searches for .mmesh in the same directory as .model or in a Mesh folder located in the parent directory.

gltf2model outputs official Unity 2022.3 native meshes, which can be directly repacked into ABA.

<br>
Please run convert2gltf on .model files, NOT on .mmesh files.

An .mmesh file is just the Unity Mesh asset itself. Converting it directly results in a glTF with no skeleton/armature, no skinning weights, no morph targets (blend shapes), no material names, and no UV1 through UV7.

Bone hierarchy, morph deltas, and material names are all stored inside the .model file.

Running convert2gltf on an .mmesh file produces a single-bone skinned mesh intended strictly for preview purposes.

Running convert2gltf on an .mmesh file will print a warning message reminding you to run the conversion on the .model file instead.

<br>
Blender Import Tips:

In the glTF importer's Bones & Skin panel, you must uncheck Guess Original Bind Pose and set Bone Dir to "Temperance" or "Best Guess" to obtain an octahedral skeleton.

Only keep Bone Dir set to "Blender" if round-trip accuracy (re-exporting via gltf2model) is more important than viewport display (e.g., when you do not need to edit bones). This yields the most accurate data, intentionally displaying each joint as a small faceted sphere/stub; for accessories with very few joints, the remaining nodes in the skeleton will be imported as plain axis empties.

Unchecking Guess Original Bind Pose is mandatory because KCES's bindpose is baked under an armature with body scaling, which differs from the node rest pose. Blender discards the scale component when inferring the bind pose, causing the entire skeleton to break/distort (since nearly every node in clothing models serves as a joint).

<br>
Blender Export Tips:

Blender's glTF exporter does not export shape key (morph target) tangents by default, and it drops the mesh TANGENT attribute entirely unless you enable it. To keep morph normals and tangents through the round trip, enable "Tangents" and "Shape Key Tangents" and keep "Shape Key Normals" checked in the Data panel.

A glb that lost its morph normals or tangents still converts and still loads: gltf2model zero-fills the missing deltas so the arrays stay as long as v_index, which is what the game's TMorphSkin.FixBlendValues requires. Those zero deltas mean the morph no longer adjusts normals or tangents, so enable the options above when you care about shading.

KCES's built-in **Export to COM3D2.5** requires the `SkinnedMeshRenderer` to be a direct child of the model root. Blender may place the mesh below an Armature node; older `gltf2model` output kept that nesting, allowing the model to load but causing `ExportCM.ExportModel` to pass null bytes to `WriteExportData`. **This issue is fixed in v2.5.2.** From that version onward, `gltf2model` adds a separate root renderer for nested meshes and updates `modelName` to its unique name. It keeps the original nodes, parent relationships, armature scaling, and skin joints. No additional Blender setting or CLI flag is required for this hierarchy correction. To repair an existing affected model, run `convert2gltf` on its `.model`, then `gltf2model` on the resulting glb with v2.5.2 or later, and repack the output.

The added root renderer is also written into the COM3D2.5 `.model` produced by KCES's exporter. `CreateModel` attaches the `SkinnedMeshRenderer` to the node selected by `modelName`, and `ExportCM3D2ModelBinary` includes that renderer node and the preserved ordinary Transform nodes in its transform list. A model requiring this correction therefore gains one transform record. The added node uses an identity transform and preserves the original skeleton and skin bindings, so this extra record does not affect normal use.

<br>
Regarding Materials:

Unlike COM3D2, KCES models do not store full material data. A .model file only contains material filenames (e.g., xxx.mate). These .mate files are packed inside .materialassets containers, where each entry carries a virtual filename such as crc_dress044_shoe.mate, along with game-specific shader parameters and texture references.

convert2gltf exports only a named placeholder material for each submesh. To edit actual material properties, edit the corresponding .mate file inside .materialassets.

Please note: The absence of exported material data does NOT mean UVs are missing—UVs are preserved normally. In Blender, material slots correspond to the order of SubMeshes. The assignment of faces to material slots determines how SubMeshes are split: assigning faces to a different material slot will output them as an independent SubMesh bearing that slot's material name upon export.

Texture coordinates correspond by position: Blender's UV Maps list is exported sequentially as TEXCOORD_0 through TEXCOORD_7, mapping directly to Unity's UV0 through UV7. The names of the UV layers do not matter.

The main texture always samples the first layer (UV0). The usage of remaining UV sets is determined by the shader specified in the corresponding .mate file. When modifying official models, please keep the total count and order of UV layers unchanged.

The V-axis flipping between glTF and Unity is handled automatically in both directions. If you want to preview textures in Blender, use convert2image to convert extracted Texture2D assets into image files and connect them to the Base Color of your Blender shaders. These preview nodes will not be exported back into the .glb file.

To actually modify game textures, use convert2texture2d; to modify material parameters, work with .materialassets.

In summary: concrete shader, color, or texture data in Blender are ignored during export, but UVs, material order, and material names ARE used.

Note on a specific detail:

The .glb file generated by convert2gltf keeps a backup copy of the material name list in the kcesModel section of the file's extras. For lossless round-tripping, gltf2model gives priority to this copy.

However, Blender discards document-level extras by default upon re-export. Therefore, after editing in Blender, export relies on the material slot names instead. At this stage, every material must be named—unnamed/anonymous materials will be rejected.

<br>
Essentially, the conversion between glb and model + mmesh is strictly a format mapping based on specifications. I cannot guarantee the consequences of editing, and creating a model from scratch is likely not supported (untested). Detailed model editing will require dedicated Blender plugins (which is beyond my control).

<br>
Animation export supports explicit rotation, position, scale, and Euler curves with Transform paths.

Audio export selects file extensions based on OGG, WAV, or FSB5 data signatures. It only extracts existing raw encoded data without transcoding the audio.

### NEI and CSV

```powershell
MeidoSerialization.exe convert2csv .\table.nei
MeidoSerialization.exe convert2nei .\table.csv
MeidoSerialization.exe convert2nei .\table.csv --format kces
```

NEI cell text comes in two encodings and the container carries no marker for either one, so the game that reads the
table decides: COM3D2 reads cells as Shift-JIS (CP932) while KCES reads them as UTF-8. `convert2csv` detects the
encoding from the cell bytes, so tables from both games are decoded correctly, but the CSV keeps no trace of which game
it came from.

`convert2nei` therefore has to be told which game will read the table, and by default it reuses the format of the .nei
it is about to overwrite, which keeps a round trip intact. When no such file exists yet it falls back to COM3D2. Pass
`--format kces` when writing a table for KCES, otherwise Japanese text shows up as garbage in-game.

`--format` accepts `auto` for that inference, `com3d2` for a Shift-JIS table, and `kces` for a UTF-8 table. The generic
`convert` command takes the same values.

An ASCII-only table carries no encoding evidence and is reported as Shift-JIS when read. This is harmless, because the
two encodings produce identical bytes for ASCII.

CSV files are read and written as RFC 4180 comma-separated UTF-8 with BOM. A character that cannot be encoded in
the selected encoding causes `convert2nei` to fail instead of silently replacing it.

### CRC3D3 MessagePack tables

```powershell
MeidoSerialization.exe convert .\csv\cast_data.neimp
MeidoSerialization.exe convert .\csv\cast_data.neimp.json
```

`.neimp` is the MessagePack successor of `.nei`: the payload is a MessagePack-CSharp object graph, optionally
compressed as Lz4BlockArray, and it holds only `null`, booleans, unsigned integers, `float32`, strings, arrays, and
maps. `convert` writes `<name>.neimp.json` next to the file and reads it back, and `determine` reports it as the
`neimp` type of the CRC3D3 game. `convert2json` and `convert2mod` accept the same pair. The gRPC and MCP surfaces
expose it as `crc3d3.neimp`.

The JSON is a direct dump of the value tree with no envelope, and the published schema only records that container contract. Two rules keep it reversible: a map key
spelled as a canonical decimal integer is written back as an integer key, and a number whose spelling is the shortest
`float32` form stays single precision while everything else is written as `double`.

## Archive commands

### COM3D2 ARC

| Command                          | Purpose                                                  |
|----------------------------------|----------------------------------------------------------|
| `listArc <file>`                 | List every stored path                                   |
| `unpackArc <file-or-directory>`  | Unpack complete ARC files                                |
| `packArc <directory>`            | Pack a directory while preserving its relative structure |
| `extractArc <file-or-directory>` | Extract selected entries by extension or exact path/name |

```powershell
# Browse and unpack
MeidoSerialization.exe listArc .\game.arc
MeidoSerialization.exe unpackArc .\game.arc
MeidoSerialization.exe unpackArc .\game.arc -o .\game_files

# Repack a directory; default output is <directory-name>.arc
MeidoSerialization.exe packArc .\game_files
MeidoSerialization.exe packArc .\game_files -o .\custom.arc

# Extract all .menu files
MeidoSerialization.exe extractArc .\game.arc --ext menu

# Extract one exact path
MeidoSerialization.exe extractArc .\game.arc --file menu\parts\body.menu -o .\selected

# A bare filename works only when it is unique inside the ARC
MeidoSerialization.exe extractArc .\game.arc --file body.menu
```

Exactly one of `--ext` or `--file` is required. `--file` is only available for one ARC, not a directory of ARCs. Full
stored paths are matched first; bare filenames are matched case-insensitively and rejected when ambiguous. Encrypted ARC
files are not supported.

### KCES CT and ABA

| Command                         | Purpose                                                             |
|---------------------------------|---------------------------------------------------------------------|
| `listCt <file-or-directory>`    | List virtual files stored in CT/VirtualDirectory containers         |
| `genCt <file-or-directory>`     | Generate the companion .ct catalog from a .aba file                 |
| `listAba <file-or-directory>`   | List Unity objects with PathID, type, size, and name                |
| `unpackAba <file-or-directory>` | Extract supported UnityFS assets into type directories              |
| `packAba <directory>`           | Scan a plain resource directory and create a matching ABA + CT pair |

```powershell
# CT
MeidoSerialization.exe listCt .\my_mod.ct
MeidoSerialization.exe genCt .\my_mod.aba

# ABA
MeidoSerialization.exe listAba .\my_mod.aba
MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files

# Creates my_mod.aba and my_mod.ct in the parent directory of .\aba_files
MeidoSerialization.exe packAba .\aba_files -o my_mod
```

For `packAba`, `--output` is a base name, not an output directory or full filename. With no `--output`, the input
directory name is used. The packer targets the library's canonical Unity 2022.3.35f1 layout. Encrypted `abap` bundles
can be detected but not decrypted.

`.ct` files are lookup tables (catalog plus ExtensionNameList data), so they are not unpacked into directories.
To view one, use `listCt` or `inspectKcesCatalog`; to edit one, use the `convert` command, which round-trips a
`.ct` through an editable `.ct.json` envelope.

**Version 2.6.0 changed how `unpackAba` names [standalone Unity objects](native-unity-object.md#english).**
Use `--type mskces` for `MSKCESO1` files, including `Mesh/body.mmesh` and `Material/body.material.mskces`.
Use `--type mskces.json` for their editing JSON. Game files such as `TextAsset/dress.model` keep their names.

### KCES MOD editing workflow

`packAba` builds the packing manifest automatically from the directory contents, and `genCt` rebuilds the catalog
for an existing `.aba`. To edit a texture, convert it to PNG, edit it, then convert it back so repacking picks up
the change:

```powershell
MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files
MeidoSerialization.exe convert2image .\aba_files\Texture2D\my_texture.tex
# edit my_texture.png, then rebuild the native Texture2D in place
MeidoSerialization.exe convert2texture2d .\aba_files\Texture2D\my_texture.png
MeidoSerialization.exe packAba .\aba_files -o my_mod
```

`convert2texture2d` has to keep the original file name and pixel dimensions, and it always rebuilds inline RGBA32
while keeping the original mip level count by default. See [Editing a Sprite](#editing-a-sprite) for why, and for
how the same route changes a Sprite.

KCES 1.34.5 reads a parts container only from a file named exactly `<aba_name>.menuassets` or
`<aba_name>.materialassets`, and it compares that name case-sensitively against entries it registered in lowercase.
The output name passed to `-o` therefore has to be all lowercase and has to match the container file names inside
the package (renaming the containers instead works too), and it cannot be the same as an existing filename. When
packing an unpack directory without `-o`, the default output name strips the `.aba_unpacked` suffix so the original
name is kept. `packAba` prints a warning for:

- an output name that is not all lowercase
- a `.menuassets` or `.materialassets` whose name does not match the output name
- `.materialassets` entries the game can never look up: a material `fileName` has to end in `.mate` and stay
  lowercase, because the game appends `.mate` to extensionless lookup names and hashes them ignoring case, while
  the stored ID is the case-sensitive hash of the file name

`packAba` and `genCt` write default catalog metadata (`catalogType` Parts, `packageType` Plugin, priority 0).
To customize the metadata, edit the generated `.ct` through its JSON envelope:

```powershell
MeidoSerialization.exe convert .\my_mod.ct        # produces my_mod.ct.json
# edit catalog fields such as catalogType, packageType, priority, subName
MeidoSerialization.exe convert .\my_mod.ct.json   # writes my_mod.ct back
```

`inspectKcesCatalog` prints the `AssetBundleCatalog` and `ExtensionNameList` data from a CT:

```powershell
MeidoSerialization.exe inspectKcesCatalog .\existing_mod.ct
```

## Global flags

`--strict` (`-s`) asks type filtering and `determine` to validate content instead of relying only on names and
extensions. `--type` (`-t`) limits directory operations to one native type or its editing JSON form.

```powershell
# Leading dots are optional
MeidoSerialization.exe convert2json --type .menu .\mods

# Native only
MeidoSerialization.exe convert2json --type dbconf .\mods

# Editing JSON only
MeidoSerialization.exe convert2mod --type dbconf.json .\editing

# Strict content-based matching
MeidoSerialization.exe determine --strict --type preset .\presets
```

Common filters include COM3D2 types (`menu`, `mate`, `pmat`, `col`, `phy`, `psk`, `anm`, `model`, `preset`,
`tex`, `nei`, `arc`, `bytes`), generic types (`image`, `csv`), and KCES types such as `mskces`, `menuassets`,
`materialassets`, `pmatassets`, `dbconf`, `dbcol`, `db2conf`, `dsbconf`, `dsb2conf`, `dslconf`, `dsl2conf`,
`dslcol`, `ikcol`, `ikcol.bytes`, `limbcol`, `hitcheck`, `undressdat`, `undresspdat`, `nson`, `ct`, `aba`,
`bridge_session`, `brd`, `enm`, `sad`, `system`, `paths`, `maid_collider`, and the CRC3D3 type `neimp`.

Use `MeidoSerialization.exe <command> --help` for the flags registered by the current build.

## gRPC server

### Start a local server

```powershell
# Unrestricted convenience mode for a trusted local client
MeidoSerialization.exe serve grpc --listen 127.0.0.1:50051

# Restricted root-ID mode
MeidoSerialization.exe serve grpc `
  --listen 127.0.0.1:50051 `
  --root mods=C:\Games\COM3D2\Mod
```

With no `--root` or `--restrict-paths`, the server reports `FILESYSTEM_MODE_UNRESTRICTED` and accepts direct
server-local `input.path` values. Supplying either option reports `FILESYSTEM_MODE_RESTRICTED`; direct paths are then
rejected and local files must use a configured root. `--restrict-paths` with no roots denies all server-local file
inputs while inline and blob inputs remain available.

The versioned service is `meido.serialization.v1.SerializationService`. Server reflection and the standard gRPC health
service are enabled. If [grpcurl](https://github.com/fullstorydev/grpcurl) is installed, discovery can be checked with:

```powershell
grpcurl -plaintext 127.0.0.1:50051 list
grpcurl -plaintext -d '{}' 127.0.0.1:50051 meido.serialization.v1.SerializationService/GetCapabilities
```

The following examples detect the same file in convenience and restricted modes:

```powershell
# Convenience mode: absolute path on the gRPC server machine
grpcurl -plaintext `
  -d '{"input":{"path":"C:\\Games\\COM3D2\\Mod\\menu\\sample.menu"}}' `
  127.0.0.1:50051 meido.serialization.v1.SerializationService/Detect

# Restricted mode: public root ID plus a path beneath that root
grpcurl -plaintext `
  -d '{"input":{"file":{"rootId":"mods","relativePath":"menu\\sample.menu"}}}' `
  127.0.0.1:50051 meido.serialization.v1.SerializationService/Detect
```

Registered RPCs:

| RPC                                  | Purpose                                                                                           |
|--------------------------------------|---------------------------------------------------------------------------------------------------|
| `GetCapabilities`                    | Discover filesystem mode, root IDs, formats, limits, and Schema/Guide metadata                    |
| `GetFormatSchema`                    | Return the Draft 2020-12 editing JSON Schema for one convertible format                           |
| `GetFormatGuide`                     | Return the source-reviewed semantic Guide associated with that Schema                             |
| `Detect`                             | Detect a native or editing JSON artifact                                                          |
| `Convert`                            | Convert native ↔ editing JSON                                                                     |
| `Validate`                           | Apply the published Schema, cross-field rules, and native serializer validation                   |
| `Upload`, `Download`, `DeleteBlob`   | Manage process-local, TTL-limited large temporary blobs                                           |
| `ListArchive`, `ExtractArchiveEntry` | Page through or extract ARC, CT/VirtualDirectory, ABA, `.asset_bg`, and `.asset_scene` containers |

An input artifact uses exactly one source: inline bytes with a filename, a server-issued blob ID, unrestricted
`path`, or restricted `file { root_id, relative_path }`. KCES standalone Unity objects use the self-describing
`MSKCESO1` container. Results that do not fit inline are returned as blob references.

Important security and storage behavior:

- No root flags select unrestricted mode; `path` may be absolute or relative to the server process working directory
- `--root id=directory` is repeatable, read-only, and automatically selects restricted mode
- `--restrict-paths` explicitly selects restricted mode; direct `path` inputs are rejected
- Root-relative paths cannot be absolute, contain `..`, use a volume name, or escape the selected root
- The default listener is `127.0.0.1:50051`
- Non-loopback listeners require `--allow-remote`, which still provides no TLS, authentication, or authorization;
  combining it with unrestricted mode lets remote clients read any regular file allowed by the server process account
- gRPC never installs converted output into a local path or root; results remain inline or blob-based
- Default limits are 4 GiB per blob, 16 GiB total, 4096 blobs, a 30-minute TTL, and 3 MiB inline per artifact
- `--blob-dir` is exclusively locked for the server lifetime; a second process using it fails before cleanup
- Archive pages default to 128 entries and accept at most 1000 entries per request

Relevant flags are `--root`, `--restrict-paths`, `--max-blob-mib`, `--max-total-blob-mib`, `--max-blobs`, `--blob-ttl`,
`--inline-mib`, `--blob-dir`, and `--allow-remote`. The inline limit cannot exceed 3 MiB. See the complete
[transport API reference](transport-api.md).

## MCP stdio server

### Add it to an MCP host

MCP runs over stdio as a child process; it does not expose SSE, HTTP, or Streamable HTTP endpoints. If the Host presents
a transport selector, choose `stdio`. Host configuration formats vary; this generic JSON example uses restricted roots
and is the recommended starting point:

```json
{
  "mcpServers": {
    "meido-serialization": {
      "command": "C:\\Tools\\MeidoSerialization.exe",
      "args": [
        "mcp",
        "--root",
        "mods=C:\\Games\\COM3D2\\Mod",
        "--write-root",
        "work=C:\\MeidoWork"
      ]
    }
  }
}
```

For a trusted local host, the shortest launch is:

```powershell
MeidoSerialization.exe mcp
```

| Mode           | How it is selected                                  | Read arguments              | Write arguments                           | Security boundary                                      |
|----------------|-----------------------------------------------------|-----------------------------|-------------------------------------------|--------------------------------------------------------|
| `unrestricted` | No path-related flags                               | `path`                      | `output_path`                             | Any regular file allowed by the server process account |
| `restricted`   | Any `--root`, `--write-root`, or `--restrict-paths` | `root_id` + `relative_path` | `output_root_id` + `output_relative_path` | Configured roots only                                  |

`--root` is read-only. `--write-root` is writable and can also be read. `--restrict-paths` with no roots intentionally
denies all file access. Only MCP protocol messages go to stdout; diagnostics go to stderr.

### MCP tools

| Tool                          | Purpose                                                                                  |
|-------------------------------|------------------------------------------------------------------------------------------|
| `meido.detect_file`           | Detect format ID, version, representation, and file metadata                             |
| `meido.inspect_file`          | Convert a reasonably small native file to inline editing JSON for inspection             |
| `meido.validate_editing_json` | Validate inline or file-based editing JSON with Schema plus the native serializer        |
| `meido.convert_file`          | Convert native/editing JSON and atomically install the primary file                     |
| `meido.list_archive`          | Return one bounded page of exact archive entry names                                     |
| `meido.extract_archive_entry` | Extract one exact listed entry to the authorized destination                             |

`--max-result-mib` defaults to 2 MiB and limits inline inspect/list results. Use `meido.convert_file` for a larger JSON
document. `--max-write-mib` defaults to 512 MiB for the primary output. Writes are staged, size/hash checked, and rolled
back if installation fails.

`meido.validate_editing_json` accepts either a file location or inline `editing_json`, and its input schema requires
`name` whenever inline JSON is supplied. `meido.convert_file` derives the required input representation from `target`:
`target=editing_json` reads a native game file and `target=native` reads an editing JSON document.
`meido.list_archive` publishes its `page_size` bounds in the input schema, rejects an out-of-range value, and reports the
effective value as `page_size`.

### MCP resources, Prompt, and portable editing skill

| Entry point                          | What it returns                                                                                                                              |
|--------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------|
| `meido://capabilities`               | Active filesystem mode, root IDs, writable root IDs, limits, format capabilities, Schema/Guide metadata, and the MCP format support boundary |
| `meido://schemas/{format_id}`        | Exact Draft 2020-12 structural contract for editing JSON                                                                                     |
| `meido://guides/{format_id}`         | Field inventory, semantic evidence, edit roles, risks, invariants, commands, and value sets                                                  |
| `meido://skills/editing/{format_id}` | Portable Markdown editing workflow plus the current filesystem write policy                                                                  |
| `meido.edit_format`                  | Prompt that combines an objective with the rendered skill and embeds the exact Schema and Guide                                              |

The portable skill is an MCP `text/markdown` resource, not an automatically installed Codex/host plugin. Reading the
skill resource alone does not replace reading the Schema and Guide: it links to both and defines the preservation,
validation, and write workflow. `meido.edit_format` is the convenient option because it returns the skill text and the
complete Schema and Guide in the same Prompt result. The Prompt prepares context; it does not edit a file by itself.

The verification data is split by scope:

| Scope                                  | Values or claims                           | Meaning                                                                                            |
|----------------------------------------|--------------------------------------------|----------------------------------------------------------------------------------------------------|
| Whole-file `format_verification.level` | `serialization_verified`, `schema_only`    | Whether the file's serialization contract, or only its generated structure, is known               |
| Field `verification.serialization`     | `status: verified`, `authority: ai\|human` | Format, position, or read/write behavior is checked; game meaning is not implied                   |
| Field `verification.source_semantics`  | `status: verified`, `authority: ai\|human` | Purpose or consumption path is checked against game source and includes serialization verification |
| Field `verification.game_behavior`     | `status: verified`, `authority: ai\|human` | Behavior is confirmed from an actual game-runtime observation                                      |

`schema_only` is not a certification and therefore uses `authority: generated`. An empty field `verification` object
means schema-derived only: preserve the value and do not infer behavior from its name. `field_coverage` is a count
summary, not a way to promote a field. The Schema mirrors this information through root
`x-meido-format-verification` and property-level `x-meido-verification` annotations.

For example, this field has source-reviewed semantics, but not an actual in-game behavior observation:

```json
{
  "format_verification": {
    "level": "serialization_verified",
    "authority": "ai"
  },
  "field_coverage": {
    "total": 42,
    "serialization_verified": 42,
    "source_verified": 8,
    "game_behavior_verified": 0,
    "schema_derived": 0
  },
  "fields": [
    {
      "json_path": "/example",
      "verification": {
        "serialization": {"status": "verified", "authority": "ai"},
        "source_semantics": {"status": "verified", "authority": "ai"}
      }
    }
  ]
}
```

The skill requires the model/client to:

1. Read `meido://capabilities` and choose a format with `has_editing_schema` and `has_format_guide`
2. Read and verify the Schema and Guide, including matching `schema_id`
3. Detect and inspect the actual input rather than constructing a replacement document from defaults
4. Make only the requested change and preserve ordering, duplicates, null/empty distinctions, integer width, raw fields,
   identifiers, hashes, unknown future data, and base64 bytes
5. Follow reviewed `edit_role`, invariants, command ordering, and `value_set_refs`; never invent game constants
6. Submit the complete document to `meido.validate_editing_json`
7. Convert only after validation succeeds and follow the write policy rendered into the skill
8. Treat visual/behavioral correctness as requiring in-game verification; Schema/native validation cannot prove it

`meido.edit_format` requires `format_id` and `objective`. An MCP Prompt has no input schema in the protocol, so those
required parameters are declared in the Prompt's own argument list. Its optional path arguments depend on the active
mode:

| Mode           | Optional input/output Prompt arguments                                           |
|----------------|----------------------------------------------------------------------------------|
| `unrestricted` | `input_path`, `output_path`                                                      |
| `restricted`   | `input_root_id`, `input_relative_path`, `output_root_id`, `output_relative_path` |

Example objective for a restricted MCP host:

```text
Prompt: meido.edit_format
format_id: com3d2.menu
objective: Change only the menu display name and preserve every unrelated command
input_root_id: mods
input_relative_path: menu/parts/example.menu
output_root_id: work
output_relative_path: menu/parts/example.menu
```

Native-only/detect-only formats such as `com3d2.arc` or `com3d2.tex` do not expose an editing Schema, Guide, skill, or
edit Prompt workflow. Always discover capabilities instead of guessing a resource URI. The advertised format list is the
complete MCP support set: `format_support_boundary` states that a file type absent from it is never detected, converted,
validated, or listed through MCP, and `cli_only_operations` names the conversions that require the command line, such as
`.nei` CSV conversion, texture and Sprite image export, Mesh/AnimationClip glTF export, AudioClip extraction, and
whole-container packing or unpacking.

## Build from source

```powershell
git clone https://github.com/MeidoPromotionAssociation/MeidoSerialization.git
Set-Location MeidoSerialization
go build -o MeidoSerialization.exe .
```

Other useful commands:

```powershell
MeidoSerialization.exe version
MeidoSerialization.exe completion powershell
MeidoSerialization.exe <command> --help
```

---

# 简体中文

# MeidoSerialization 命令行工具

MeidoSerialization CLI 把仓库中的 COM3D2/CM3D2 与 KCES 序列化功能做成了普通文件命令，同时提供版本化的 protobuf/gRPC 服务和
MCP stdio 服务。既可以处理单个文件，也可以递归处理整个目录。完整的格式清单请查看[主 README](../README.md#支持的格式)。

转换得到的 JSON 可能是紧凑格式，也可能带有缩进，这取决于原格式。空白不属于编辑协议，可以放心使用 JSON
格式化工具改善可读性。对于编辑器已经支持的格式，也可以使用
[COM3D2 MOD EDITOR V2](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR)
打开本工具生成的文件。

## 下载和运行前准备

- 普通用户可以从 [GitHub Releases](https://github.com/MeidoPromotionAssociation/MeidoSerialization/releases) 下载预编译的
  Windows 可执行文件
- 从源码构建需要 Go 1.26.5 或更高版本，与 `../go.mod` 保持一致
- COM3D2 TEX 与普通图片互转需要 ImageMagick 7 或更高版本，并确保 `magick` 命令已加入 `PATH`

以下示例均使用 PowerShell。示例假设 `../MeidoSerialization.exe` 位于当前目录，因此使用 `.\`
前缀；如果已经把它加入 `PATH`，也可以省略该前缀。路径中有空格时，请用双引号包住完整路径。

## 从这里开始

### 最常用的转换

不知道该用哪个命令时，可以先看这四条：

~~~powershell
# 原生游戏文件 -> 同目录下的编辑 JSON
.\MeidoSerialization.exe convert2json .\example.menu
# 输出：.\example.menu.json

# 编辑 JSON -> 同目录下的原生游戏文件
.\MeidoSerialization.exe convert2mod .\example.menu.json
# 输出：.\example.menu

# 让工具根据输入自动选择转换方向
.\MeidoSerialization.exe convert .\example.menu
.\MeidoSerialization.exe convert .\example.menu.json

# 不确定文件类型时，先按内容识别
.\MeidoSerialization.exe determine --strict .\unknown_file
~~~

转换命令通常把结果写到输入文件旁边，并可能覆盖同名的既有输出文件。编辑重要游戏数据前，建议先备份。下面是一个可以直接照着操作的完整流程：

~~~powershell
# 1. 备份原文件
Copy-Item .\body.menu .\body.menu.bak

# 2. 确认工具识别到的格式
.\MeidoSerialization.exe determine --strict .\body.menu

# 3. 转成可编辑 JSON
.\MeidoSerialization.exe convert2json .\body.menu

# 4. 使用熟悉的编辑器修改 body.menu.json
notepad .\body.menu.json

# 5. 转回原生文件；默认会写回 body.menu
.\MeidoSerialization.exe convert2mod .\body.menu.json
~~~

常见默认输出名如下：

| 输入示例               | 命令                | 默认输出                                        |
|------------------------|---------------------|-------------------------------------------------|
| `example.menu`         | `convert2json`      | `example.menu.json`                             |
| `example.menu.json`    | `convert2mod`       | `example.menu`                                  |
| `texture.tex`          | `convert2image`     | `texture.png`                                   |
| `image.png`            | `convert2tex`       | `image.tex`                                     |
| `Texture2D\my_tex.png` | `convert2texture2d` | 原生 KCES `my_tex.tex`                          |
| `body.mmesh`           | `convert2gltf`      | `body.glb`                                      |
| `dress.model`          | `convert2gltf`      | 含其 `.mmesh` 骨架、蒙皮与 morph 的 `dress.glb` |
| `dress.glb`            | `gltf2model`        | `dress.model` 与 `dress.mmesh`                  |
| `voice.audioclip.mskces`      | `convert2audio`     | 根据数据签名输出 `voice.ogg`、`.wav` 或 `.fsb`  |
| `table.nei`            | `convert2csv`       | `table.csv`                                     |
| `table.csv`            | `convert2nei`       | `table.nei`                                     |
| `example.arc`          | `unpackArc`         | `example.arc_unpacked\`                         |
| `example.ct`           | `convert`           | `example.ct.json`                               |
| `example.aba`          | `unpackAba`         | `example.aba_unpacked\`                         |
| `example.aba`          | `genCt`             | `example.ct`                                    |

对 `.mmesh` 使用 `convert2gltf` 只会导出几何体。只要有 `.model` 引用了该网格，就应该转换那个 `.model`：它会自动找到
`.mmesh`，并补上 `.mmesh` 本身不保存的骨架、蒙皮权重、变形目标和材质名。详见
[KCES Model、Mesh、AnimationClip 与 AudioClip](#kces-modelmeshanimationclip-与-audioclip)。

`.undressdat` 和同名的 `.undresspdat` 是一个整体：游戏会同时读取两个文件，任一缺失就中止整套脱衣设置，因此该内衣
加载后完全没有扒开效果。只转换或只打包其中一半时会给出提示。

### 批量转换目录

把目录而不是单个文件传给命令，就会递归处理其中匹配的文件：

~~~powershell
# 把目录下所有支持编辑的原生格式转成 JSON
.\MeidoSerialization.exe convert2json .\mods

# 只转换原生 KCES .dbconf 文件
.\MeidoSerialization.exe convert2json --type dbconf .\mods

# 只把 .menu 编辑 JSON 转回原生文件
.\MeidoSerialization.exe convert2mod --type menu.json .\editing

# 按文件内容严格识别目录中的所有已知文件
.\MeidoSerialization.exe determine --strict .\mods
~~~

大多数专用目录命令会并发处理文件。遇到一个坏文件时，它会打印错误并继续处理其余文件，整批处理结束后命令会以非零状态退出，
因此失败的批次不会伪装成成功。泛用 `convert` 命令按顺序处理目录，适合混合输入，但通常比专用命令慢。

如果目录里同时存在原生文件和由它导出的图片或 CSV，两者都会被覆盖，这正是双向命令的意义：`convert` 会按各自即将替换掉的
那个文件的格式写回，因此同基名的 `.png` 与 `.tex` 会收敛成一致的一组，而不会互相破坏，同基名的每一个原生 Texture2D 都会
被写成同一份内容。`.nei` 与 `.csv`、`.menu` 与 `.menu.json` 同理。排序靠前的那个文件决定这一组的内容，所以两者内容若已经
不一致，另一侧的改动会丢失。请务必备份。

在目录模式下，`convert` 会先用文件后缀缩小图片候选范围再交给 ImageMagick，避免对每个文件都启动一次 ImageMagick。后缀
看起来像图片、但 ImageMagick 读不出来的文件按「不是图片」处理并跳过，不会让整批失败。单个文件完全由 ImageMagick 裁定，
`--type image` 也能让目录穷举。

## 文件转换命令

### 原生格式与编辑 JSON

| 命令                        | 用途                                                       |
|-----------------------------|------------------------------------------------------------|
| `convert2json <文件或目录>` | 把支持的 COM3D2/KCES 原生数据转换为相邻的编辑 JSON         |
| `convert2mod <文件或目录>`  | 去掉末尾的 `.json`，把编辑 JSON 编码回原生格式             |
| `convert <文件或目录>`      | 自动选择原生 ↔ JSON、TEX ↔ 图片、NEI ↔ CSV，或解包单个 ARC |
| `determine <文件或目录>`    | 报告游戏、文件类型、表示形式、签名、版本和大小             |

示例：

~~~powershell
# COM3D2
.\MeidoSerialization.exe convert2json .\body.menu
.\MeidoSerialization.exe convert2json .\body.mate
.\MeidoSerialization.exe convert2mod .\body.mate.json

# KCES 部件、物理与碰撞数据
.\MeidoSerialization.exe convert2json .\parts\hair.menuassets
.\MeidoSerialization.exe convert2json .\physics\default_hairf.dbconf
.\MeidoSerialization.exe convert2mod .\physics\default_hairf.dbconf.json

# KCES 容器与状态文件
.\MeidoSerialization.exe convert2json .\character.perset
.\MeidoSerialization.exe convert2json .\system.dat
.\MeidoSerialization.exe convert2json .\catalog.ct

# 独立的 Unity 原生对象；JSON envelope 会保留文件内嵌的 TypeTree 信息
.\MeidoSerialization.exe convert2json .\Texture2D\body.tex
.\MeidoSerialization.exe convert2mod .\Texture2D\body.tex.json
~~~

COM3D2 TEX 图片请使用 `convert2image`，解包 `.aba` 请使用
`unpackAba`。泛用 `convert` 同样会解包 `.arc`，但 `unpackArc` 会并发处理，批量较大时更快。

### 图片与 COM3D2 TEX

~~~powershell
# COM3D2 TEX -> PNG（默认）
.\MeidoSerialization.exe convert2image .\texture.tex

# COM3D2 TEX -> ImageMagick 支持的其他图片格式
.\MeidoSerialization.exe convert2image .\texture.tex --format webp

# KCES 原生 Texture2D -> PNG 或 DDS
# PNG 是正立的；DDS 原样透传 Unity 块数据，因此保持自下而上的行序
.\MeidoSerialization.exe convert2image .\Texture2D\body.tex --format png
.\MeidoSerialization.exe convert2image .\Texture2D\body.tex --format dds

# KCES 原生 Sprite 目前只输出 PNG
.\MeidoSerialization.exe convert2image .\Sprite\icon.tex --format png

# 图片 -> COM3D2 TEX；默认保留 PNG 数据
.\MeidoSerialization.exe convert2tex .\texture.png

# 图片 -> 使用 DXT 压缩的 TEX；--compress 会自动关闭强制 PNG
.\MeidoSerialization.exe convert2tex .\texture.png --compress

# PNG 或 JPEG -> 原生 KCES Texture2D（重建为内联 RGBA32）
.\MeidoSerialization.exe convert2texture2d .\my_texture.png

# 同上，但强制生成直到 1×1 的完整 mip 链
.\MeidoSerialization.exe convert2texture2d .\my_texture.png --mipmap full

# 同上，但写出 DXT1 或 DXT5 而不是无损 RGBA32
.\MeidoSerialization.exe convert2texture2d .\my_texture.png --compress
~~~

`convert2tex` 默认写出 TEX 1010。只有旁边存在有效的 `.uv.csv` 图集矩形信息时，才会写出
1011。详情见 [TEX 1011 常见问题](../README.md#关于-1011-版本的-tex)。也可以显式使用 `--forcePng=false`；`--compress`
的优先级更高。

导出图片时，CLI 按 `.tex` 文件的内容区分 COM3D2 的 TEX、KCES 的 Texture2D 和 Sprite。`convert2tex` 写出 COM3D2 TEX，
`convert2texture2d` 重建 KCES Texture2D。对 PNG 或 JPEG 执行 `convert` 时，命令会回写同名的 Texture2D，
没有同名文件时默认生成 COM3D2 TEX。`convert` 会跳过 Sprite 预览图，避免覆盖原对象。要修改 Sprite 的外观，请编辑它引用的 Texture2D。

`--mipmap` 控制重建后贴图的 mip 链。默认值 `auto` 探测即将被覆盖的那个文件声明的层数，`none` 强制单层，`full`
生成直到 1×1 的完整链。`auto` 探测不到的一律按单层处理，包括目标不存在、目标读不出来和目标解析失败三种情况。mip
链一律用盒式滤波从编辑后的像素重新生成，因为原有各级描述的是编辑前的图像，基准层一变它们就不再成立。层数超过新像素
尺寸允许的上限时会收敛到上限。泛用 `convert` 命令固定使用 `auto`。

`--compress` 写出 DXT1 或 DXT5 而不是无损 RGBA32，图像存在半透明像素时选 DXT5，否则选 DXT1。两条路径用
同一套规则生成 mip 链，因此开关压缩不会改变 mip 内容。

#### 修改 Sprite

Sprite 对象本身不存像素，因此 `convert2image` 对 Sprite 是单向的，也没有图片转 Sprite 的命令。解包后三个 Unity 对象是分开的文件：

| 文件                          | Unity 对象               | 内容                                                |
|-------------------------------|--------------------------|-----------------------------------------------------|
| `Sprite\icon.tex`          | Sprite（213）            | rect、pivot、border、渲染数据键、渲染网格、碰撞形状 |
| `SpriteAtlas\pack.partsatlas` | SpriteAtlas（687078895） | `m_RenderDataMap`，即每个 sprite 在图集中的位置     |
| `Texture2D\sactx-*.texture2d.mskces` | Texture2D（28）          | 像素                                                |

要改变 Sprite 的外观，请修改它所指向的 Texture2D 后重新打包。`Sprite/*.tex` 与 `.partsatlas` 会按字节原样透传，因此 sprite 元数据和图集映射不会有任何改变：

~~~powershell
.\MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files
.\MeidoSerialization.exe convert2image .\aba_files\Texture2D\sactx-0-512x512-BC7-pack.partsatlas-05ad4a72.texture2d.mskces
# 就地修改 PNG，保持文件名和像素尺寸不变
.\MeidoSerialization.exe convert2texture2d .\aba_files\Texture2D\sactx-0-512x512-BC7-pack.partsatlas-05ad4a72.png
.\MeidoSerialization.exe packAba .\aba_files -o my_mod
~~~

有四条限制：

- **不要改文件名。** PathID 由规范文件路径哈希得到，因此图集指向贴图的 PPtr 只认文件名。`convert2texture2d`
  会覆盖同基名的现有 `.tex` 或 `.texture2d.mskces` 正是为此，新建一个不同名的文件会让引用断掉。
- **不要改像素尺寸。** 图集里每个 `textureRect` 都是绝对像素坐标，改尺寸会让共用该贴图的所有 sprite 全部错位。
- **图集贴图是共用的。** 一张图集通常承载几百到上千个 sprite，因此只应修改目标 sprite 所占的那块区域。
- **压缩会降级，且无法写回 BC7。** `--compress` 写出 DXT1 或 DXT5，画质低于原来的 BC7。`convert2texture2d`
  完全**无法写出 BC7**——ImageMagick 没有 BC7 编码器，Go 生态也没有可用的 BC7 库。因此 BC7 图集只有两条路：
  保持无损 RGBA32（体积约增至四倍），或压成 DXT5（体积接近原图但画质更低）。两种选择都不会丢 mipmap：默认的
  `--mipmap auto` 沿用被覆盖文件原有的层数，而官方图集贴图全部是 `m_MipCount` 1，本来就没有 mipmap 可丢。真正
  带链的贴图（例如 DXT1 与 DXT5 背景图）会保留原有层数，并用编辑后的像素重新生成整条链。

直接引用 Texture2D 而不经过图集的 Sprite 同样适用以上规则，只是不涉及共用问题。用于编辑的 PNG 可以留在目录里，`packAba` 会将其识别为派生文件并跳过。

### KCES Model、Mesh、AnimationClip 与 AudioClip

这些命令处理 KCES `.model` 文件和带内嵌 TypeTree 的独立 Unity 原生对象，后者通常来自本库解包的 ABA：

~~~powershell
# Model 及其引用的 .mmesh -> 完整蒙皮的二进制 glTF 2.0（默认）
# 包含骨架、蒙皮权重、变形目标和材质名，KCES 专有字段保存在 kcesModel extras 中供反向转换使用
.\MeidoSerialization.exe convert2gltf .\TextAsset\dress.model

# glTF 或 GLB -> KCES .model 与 .mmesh（Blender 导出的单三角网格场景可直接转换）
.\MeidoSerialization.exe gltf2model .\dress.glb -o .\out

# 独立 Mesh 或 AnimationClip -> 二进制 glTF 2.0（默认）
# .mmesh 只包含几何体；只要有上面那样的 .model 引用它，就应该转换 .model
.\MeidoSerialization.exe convert2gltf .\Mesh\body.mmesh
.\MeidoSerialization.exe convert2gltf .\dance.anm

# 输出 JSON glTF，并把数据作为 data URI 内嵌
.\MeidoSerialization.exe convert2gltf .\Mesh\body.mmesh --format gltf

# 提取 AudioClip 中内嵌的编码音频，不进行转码
.\MeidoSerialization.exe convert2audio .\AudioClip\voice.audioclip.mskces

# 批量导出目录下所有匹配对象
.\MeidoSerialization.exe convert2gltf .\unpacked
.\MeidoSerialization.exe convert2audio .\unpacked
~~~

Model 转换是双向的：

`convert2gltf` 会在 `.model` 同目录或上层目录的 `Mesh`文件夹中查找 `.mmesh`；

`gltf2model` 写出官方 Unity 2022.3 原生 Mesh，可直接重新打包进 ABA。

<br>

请对 `.model` 使用 `convert2gltf` ，而不是对 `.mmesh` 使用。

`.mmesh` 只是 Unity 的 Mesh 资源本身，直接转换它得到的 glTF 没有骨架、没有蒙皮权重、没有变形目标、没有材质名，也没有 UV1 到 UV7；

骨骼层级、morph 差分和材质名都保存在 `.model` 里。

如果对 .mmesh 使用 `convert2gltf` 会得到一个单骨骼蒙皮，只能用作预览用途。

对 `.mmesh` 使用 `convert2gltf` 会打印一条提示，提示你应该对 model 使用转换。

<br>

Blender 导入提示：

在 glTF 导入器的 `Bones & Skin` 面板中，必须取消勾选 `Guess Original Bind Pose`（猜测原始绑定姿态），并把 `Bone Dir` 设为 "Temperance"（平衡） 或 "Best Guess"（最佳猜测），即可得到八面锥骨架。

只有当经 `gltf2model` 再导出的往返精度比视口显示更重要时（如果您不需要编辑骨骼），保留 `Bone Dir` 为 "Blender"，可以得到最准确的数据，此时每个关节刻意显示为小棱角球；关节很少的配饰则把骨架其余节点导入为十字轴 empty。

必须取消勾选 `Guess Original Bind Pose` 是因为 KCES 的 bindpose 是在带体型缩放的骨架下烘焙的，与节点静止姿态不同，而 Blender 反推绑定姿态时会丢弃缩放分量（服装模型几乎每个节点都是关节），整个骨架会因此错乱。

<br>

Blender 导出提示：

Blender 的 glTF 导出器默认不导出形态键（morph target）切线，并且除非手动开启，否则会整个丢弃网格的 TANGENT 属性。想让 morph 的法线和切线在往返中保留，请在 `Data` 面板中勾选 `Tangents`（切线）与 `Shape Key Tangents`（形态键切线），并保持 `Shape Key Normals`（形态键法线）勾选。

丢失了 morph 法线或切线的 glb 依然可以转换、也能被游戏正常加载：`gltf2model` 会把缺失的差分补零，使数组长度与 `v_index` 保持一致，这正是游戏的 `TMorphSkin.FixBlendValues` 所要求的。这些零差分意味着该 morph 不再影响法线与切线，因此在意光照表现时请开启上面的选项。

KCES 内置的 **Export to COM3D2.5** 要求 `SkinnedMeshRenderer` 是模型根对象的直接子节点。Blender 可能把网格放在 Armature 节点下；旧版 `gltf2model` 保留这一层级，模型虽然可以加载，但 `ExportCM.ExportModel` 会把 null 字节数组传给 `WriteExportData`。**此问题已在 v2.5.2 修复。** 从该版本起，`gltf2model` 会为嵌套网格添加独立的根层渲染节点，并将 `modelName` 更新为该节点的唯一名称，同时保留原节点、父子关系、Armature 缩放和蒙皮骨骼。此层级修正无需额外的 Blender 设置或 CLI 参数。修复已有模型时，用 v2.5.2 或更高版本对 `.model` 执行 `convert2gltf`，再对生成的 glb 执行 `gltf2model`，最后重新打包。

新增的根层渲染节点也会写入 KCES 导出的 COM3D2.5 `.model`。`CreateModel` 会把 `SkinnedMeshRenderer` 挂到 `modelName` 选中的节点上，而 `ExportCM3D2ModelBinary` 会将该渲染节点和保留下来的普通 Transform 节点收集到变换列表中。因此，经过此修正的模型会多一条变换记录。新增节点采用单位变换，原骨骼层级和蒙皮绑定关系得到保留，这条额外记录不影响正常使用。

<br>

关于材质：

KCES 的 model 不像 COM3D2 一样含有材质数据，它只包含 material 文件名（xxx.mate），而 .mate 则打包在`.materialassets` 容器中，每个条目带有形如 
`crc_dress044_shoe.mate` 的虚拟文件名，以及游戏专有的着色器参数和贴图引用。

`convert2gltf` 只为每个子网格导出一个仅有名字的占位材质。要编辑材质的具体数据请编辑对应的 `.materialassets` 中的 `.mate`。

请注意：不带材质不代表不带 UV，UV 是可以正常指定的，在 Blender 中，材质槽按 SubMesh 顺序排列，面到材质槽的分配就是 SubMesh 的拆分依据：把面指给另一个材质槽，导出后它们就成为带该槽材质名的独立 SubMesh。

纹理坐标按位置对应：Blender 的 UV Maps 列表按顺序导出为 `TEXCOORD_0` 到 `TEXCOORD_7`，对应 Unity 的 UV0 到 UV7，层的名字无关紧要。

主纹理永远采样第一层 UV0。其余 UV 组的用途由对应 `.mate` 指定的着色器决定，改造官方模型时请保持 UV 层的数量和顺序不变。

glTF 与 Unity 之间的 V 轴翻转在两个方向都会自动处理。想在 Blender 中预览贴图，可用 `convert2image` 把解包出的 `Texture2D` 转成图片接到 Blender 着色器的 Base Color 上，预览节点不会被导出回 glb；

真正修改游戏贴图用 `convert2texture2d`，修改材质参数走 `.materialassets`。

也就是说材质的具体着色器、颜色、贴图等数据是没有用的，但是 UV、材质顺序、材质命名 是有用的。

注意一个细节：

`convert2gltf` 写出的 glb 还在文件 extras 部分的 `kcesModel` 中保存了一份材质名列表副本，`gltf2model` 为保证无损往返会优先使用这份副本；

而 Blender 重新导出时默认会丢弃文档级 extras，因此经 Blender 编辑后以材质槽名字为准，此时每个材质都必须命名，匿名材质会被拒绝。

<br>

本质上 glb 到 model + mmesh 的互转只是按照格式定义进行的原样转换，我无法确定编辑后会导致什么后果，大概率也无法从零新建一个（未测试），详细的模型编辑还需要等待专用 Blender 插件出现（我对此无能为力）。

<br>

动画导出支持带 Transform 路径的显式旋转、位置、缩放和欧拉曲线。

音频导出根据 OGG、WAV 或 FSB5 数据签名选择后缀，只提取现有编码数据，不会把音频转成另一种编码。

### NEI 与 CSV

~~~powershell
.\MeidoSerialization.exe convert2csv .\table.nei
.\MeidoSerialization.exe convert2nei .\table.csv
.\MeidoSerialization.exe convert2nei .\table.csv --format kces
~~~

NEI 的单元格文本有两种编码，容器本身不携带任何标记，取决于读取该表的游戏：COM3D2 按 Shift-JIS（CP932）解码，KCES
按 UTF-8 解码。`convert2csv` 会按单元格字节内容探测编码，两种游戏的表都能正确解码，但 CSV 里不会留下它来自哪个游戏的
痕迹。

因此 `convert2nei` 必须由外部告知这张表是给哪个游戏用的，默认会沿用即将被覆盖的那个 .nei 的格式，使往返转换保持原样；
目标文件还不存在时回落到 COM3D2。如果这张表是给 KCES 用的，需要传 `--format kces`，否则游戏里会显示乱码。

`--format` 接受 `auto` 表示上述推断，`com3d2` 表示 Shift-JIS 表格，`kces` 表示 UTF-8 表格。泛用 `convert` 命令接受
同样的取值。

纯 ASCII 的表格不携带任何编码证据，读取时按 Shift-JIS 报告。这没有影响，因为两种编码对 ASCII 产生的字节完全相同。

CSV 按 RFC 4180 的逗号分隔格式读写，编码为带 BOM 的 UTF-8。如果字符无法按所选编码编码，`convert2nei`
会直接报错，不会静默替换成错误字符。

### CRC3D3 的 MessagePack 表格

~~~powershell
.\MeidoSerialization.exe convert .\csv\cast_data.neimp
.\MeidoSerialization.exe convert .\csv\cast_data.neimp.json
~~~

`.neimp` 是 `.nei` 的 MessagePack 后继格式：载荷是 MessagePack-CSharp 序列化出的对象图，可选用 Lz4BlockArray 压缩，
里面只有 `null`、布尔、无符号整数、`float32`、字符串、数组与映射。`convert` 会在文件旁边写出 `<名称>.neimp.json` 并能读回，
`determine` 会把它报告为 CRC3D3 游戏的 `neimp` 类型。`convert2json` 与 `convert2mod` 接受同一对文件，
gRPC 与 MCP 上它的格式标识符是 `crc3d3.neimp`。

JSON 是值树的直接转储，没有封套；发布出来的 Schema 也只记录这条容器约定。两条规则保证可逆：写成规范十进制整数的映射键会还原成整数键；写法等于
`float32` 最短表示的数字保持单精度，其余一律写成 `double`。

## 归档命令

### COM3D2 ARC

| 命令                      | 用途                                |
|---------------------------|-------------------------------------|
| `listArc <文件>`          | 列出 ARC 中保存的全部路径           |
| `unpackArc <文件或目录>`  | 完整解包 ARC                        |
| `packArc <目录>`          | 保持目录相对结构并打包为 ARC        |
| `extractArc <文件或目录>` | 按扩展名或精确路径/文件名选择性提取 |

~~~powershell
# 查看内容并完整解包
.\MeidoSerialization.exe listArc .\game.arc
.\MeidoSerialization.exe unpackArc .\game.arc
.\MeidoSerialization.exe unpackArc .\game.arc -o .\game_files

# 重新打包目录；默认输出为 <目录名>.arc
.\MeidoSerialization.exe packArc .\game_files
.\MeidoSerialization.exe packArc .\game_files -o .\custom.arc

# 提取所有 .menu 文件
.\MeidoSerialization.exe extractArc .\game.arc --ext menu

# 按 ARC 内的完整路径提取一个文件
.\MeidoSerialization.exe extractArc .\game.arc --file menu\parts\body.menu -o .\selected

# 只写文件名时，该名称在 ARC 中必须唯一
.\MeidoSerialization.exe extractArc .\game.arc --file body.menu
~~~

`--ext` 与 `--file` 必须且只能选择一个。`--file` 只支持单个 ARC，不支持输入 ARC
目录。工具优先匹配归档内完整路径；裸文件名不区分大小写，但重名时会拒绝提取，避免选错。目前不支持加密 ARC。

### KCES CT 与 ABA

| 命令                     | 用途                                       |
|--------------------------|--------------------------------------------|
| `listCt <文件或目录>`    | 列出 CT/VirtualDirectory 容器中的虚拟文件  |
| `genCt <文件或目录>`     | 从 .aba 文件生成配套的 .ct catalog         |
| `listAba <文件或目录>`   | 列出 Unity 对象的 PathID、类型、大小与名称 |
| `unpackAba <文件或目录>` | 按类型目录提取 UnityFS 中支持的资源        |
| `packAba <目录>`         | 扫描普通资源目录并生成配套的 ABA + CT      |

~~~powershell
# CT
.\MeidoSerialization.exe listCt .\my_mod.ct
.\MeidoSerialization.exe genCt .\my_mod.aba

# ABA
.\MeidoSerialization.exe listAba .\my_mod.aba
.\MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files

# 在 .\aba_files 的父目录生成 my_mod.aba 与 my_mod.ct
.\MeidoSerialization.exe packAba .\aba_files -o my_mod
~~~

`packAba --output`/`-o` 表示“输出基础名称”，不是输出目录，也不是完整文件名。省略时会使用输入目录名。打包器以本库规范化的
Unity 2022.3.35f1 布局为目标。工具可以识别加密
`abap` bundle，但无法解密。

`.ct` 是查找表（catalog 与 ExtensionNameList 数据），因此不再解包成目录。查看请使用 `listCt` 或
`inspectKcesCatalog`；编辑请使用 `convert` 命令，它会在 `.ct` 与可编辑的 `.ct.json` 封套之间往返转换。

**在 2.6.0 中更改了 `unpackAba` 解包[独立 Unity 对象](native-unity-object.md#简体中文)时的命名规则。**
用 `--type mskces` 筛选 `MSKCESO1` 文件，例如 `Mesh/body.mmesh` 和 `Material/body.material.mskces`。
用 `--type mskces.json` 筛选对应的编辑 JSON。`TextAsset/dress.model` 等游戏文件保留原名。

### KCES MOD 编辑流程

`packAba` 会根据目录内容自动构建打包清单，`genCt` 可以为已有的 `.aba` 重建 catalog。要编辑纹理，先把它转换成
PNG 并编辑，然后转换回原生 Texture2D，这样重新打包时才能带上改动：

~~~powershell
.\MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files
.\MeidoSerialization.exe convert2image .\aba_files\Texture2D\my_texture.tex
# 编辑 my_texture.png 后，就地重建原生 Texture2D
.\MeidoSerialization.exe convert2texture2d .\aba_files\Texture2D\my_texture.png
.\MeidoSerialization.exe packAba .\aba_files -o my_mod
~~~

`convert2texture2d` 必须保持原文件名和像素尺寸不变，且固定重建为内联 RGBA32，默认沿用原有的 mip 层数。原因以及
如何用同一条路径修改 Sprite，见[修改 Sprite](#修改-sprite)。

KCES 1.34.5 只从名字恰好为 `<aba名>.menuassets` 或 `<aba名>.materialassets` 的文件读取部件容器，而且这个名字会
与它按小写登记的条目做区分大小写的比较。因此 `-o` 指定的输出名必须全小写，并与包内的容器文件名一致（也可以
改容器名称），且不能与现有的文件重名。不指定 `-o` 直接打包解包目录时，默认输出名会去掉 `.aba_unpacked` 后缀以
保持原名。`packAba` 会在以下情况输出警告：

- 输出名不是全小写
- `.menuassets` 或 `.materialassets` 的名字与输出名不一致
- `.materialassets` 中存在游戏永远查不到的条目：材质 `fileName` 必须以 `.mate` 结尾并保持小写，因为游戏会给无
  扩展名的查找名补上 `.mate` 再按忽略大小写哈希，而条目存储的 ID 是区分大小写的文件名哈希

`packAba` 和 `genCt` 会写入默认的 catalog 元数据（`catalogType` Parts、`packageType` Plugin、priority 0）。
需要自定义元数据时，通过 JSON 封套编辑生成的 `.ct`：

~~~powershell
.\MeidoSerialization.exe convert .\my_mod.ct        # 生成 my_mod.ct.json
# 编辑 catalogType、packageType、priority、subName 等 catalog 字段
.\MeidoSerialization.exe convert .\my_mod.ct.json   # 写回 my_mod.ct
~~~

`inspectKcesCatalog` 会打印 CT 中的 `AssetBundleCatalog` 与 `ExtensionNameList`：

~~~powershell
.\MeidoSerialization.exe inspectKcesCatalog .\existing_mod.ct
~~~

## 全局筛选参数

`--strict`（`-s`）要求类型筛选和 `determine` 根据文件内容验证，而不是只依赖名称与扩展名。`--type`（`-t`）把目录操作限制到一种原生类型或对应的编辑
JSON。

~~~powershell
# 类型名前面的点可以省略
.\MeidoSerialization.exe convert2json --type .menu .\mods

# 只处理原生文件
.\MeidoSerialization.exe convert2json --type dbconf .\mods

# 只处理编辑 JSON
.\MeidoSerialization.exe convert2mod --type dbconf.json .\editing

# 根据内容严格匹配
.\MeidoSerialization.exe determine --strict --type preset .\presets
~~~

常见筛选值包括 COM3D2 类型（`menu`、`mate`、`pmat`、`col`、`phy`、`psk`、
`anm`、`model`、`preset`、`tex`、`nei`、`arc`、`bytes`），通用类型 （`image`、`csv`），以及 KCES 类型，例如 `mskces`、`menuassets`、
`materialassets`、
`pmatassets`、`dbconf`、`dbcol`、`db2conf`、`dsbconf`、`dsb2conf`、
`dslconf`、`dsl2conf`、`dslcol`、`ikcol`、`ikcol.bytes`、`limbcol`、
`hitcheck`、`undressdat`、`undresspdat`、`nson`、`ct`、`aba`、
`bridge_session`、`brd`、`enm`、`sad`、`system`、`paths`、`maid_collider`，
以及 CRC3D3 的 `neimp`。

当前版本到底注册了哪些参数，请以 `.\MeidoSerialization.exe <命令> --help` 为准。

## gRPC 服务

### 启动本地服务

~~~powershell
# 完全可信的本地客户端可以使用 unrestricted 便捷模式
.\MeidoSerialization.exe serve grpc --listen 127.0.0.1:50051

# restricted root-ID 模式
.\MeidoSerialization.exe serve grpc `
  --listen 127.0.0.1:50051 `
  --root mods=C:\Games\COM3D2\Mod
~~~

不提供 `--root` 或 `--restrict-paths` 时，服务会报告 `FILESYSTEM_MODE_UNRESTRICTED`，并接受服务端本地
`input.path`。提供其中任意参数后会报告 `FILESYSTEM_MODE_RESTRICTED`，拒绝直接路径，本地文件必须使用已配置
root。只提供 `--restrict-paths` 而不配置 root 时，会拒绝全部服务端本地文件输入，但 inline 与 blob 输入仍然可用。

版本化服务名为 `meido.serialization.v1.SerializationService`，已启用 server reflection 和标准 gRPC health
service。安装 [grpcurl](https://github.com/fullstorydev/grpcurl) 后，可以这样检查服务发现：

~~~powershell
grpcurl -plaintext 127.0.0.1:50051 list
grpcurl -plaintext -d '{}' 127.0.0.1:50051 meido.serialization.v1.SerializationService/GetCapabilities
~~~

下面分别使用便捷模式和受限模式识别同一个文件：

~~~powershell
# 便捷模式：gRPC 服务所在机器上的绝对路径
grpcurl -plaintext `
  -d '{"input":{"path":"C:\\Games\\COM3D2\\Mod\\menu\\sample.menu"}}' `
  127.0.0.1:50051 meido.serialization.v1.SerializationService/Detect

# 受限模式：公开的 root ID 加上该 root 下的路径
grpcurl -plaintext `
  -d '{"input":{"file":{"rootId":"mods","relativePath":"menu\\sample.menu"}}}' `
  127.0.0.1:50051 meido.serialization.v1.SerializationService/Detect
~~~

已注册的 RPC：

| RPC                                  | 用途                                                                        |
|--------------------------------------|-----------------------------------------------------------------------------|
| `GetCapabilities`                    | 发现文件系统模式、root ID、格式、限制和 Schema/Guide 元数据                 |
| `GetFormatSchema`                    | 返回某个可转换格式的 Draft 2020-12 编辑 JSON Schema                         |
| `GetFormatGuide`                     | 返回与该 Schema 配套、经过源码核对的语义 Guide                              |
| `Detect`                             | 识别原生或编辑 JSON artifact                                                |
| `Convert`                            | 原生格式与编辑 JSON 互转                                                    |
| `Validate`                           | 执行公开 Schema、跨字段规则和原生 serializer 验证                           |
| `Upload`、`Download`、`DeleteBlob`   | 管理进程内、有 TTL 限制的大型临时 blob                                      |
| `ListArchive`、`ExtractArchiveEntry` | 分页浏览或提取 ARC、CT/VirtualDirectory、ABA、`.asset_bg` 与 `.asset_scene` |

每个输入 artifact 必须且只能使用一种来源：带文件名的 inline bytes、服务端签发的 blob ID、unrestricted `path`，或
restricted `file { root_id, relative_path }`。KCES 独立 Unity 对象使用自描述的 `MSKCESO1` 容器。
放不进 inline 的结果会改用 blob 引用。

安全与存储行为：

- 不提供 root 参数时使用 unrestricted 模式；`path` 可使用绝对路径，或相对于服务进程当前目录的路径
- `--root id=目录` 可以重复指定，始终只读，并自动启用 restricted 模式
- `--restrict-paths` 显式启用 restricted 模式，拒绝直接 `path` 输入
- root 相对路径不能是绝对路径，不能包含 `..` 或卷名，也不能逃出所选 root
- 默认监听 `127.0.0.1:50051`
- 非 loopback 地址必须显式添加 `--allow-remote`，但这仍然没有 TLS、认证或授权；与 unrestricted
  模式组合时，远程客户端可读取服务进程账号有权限访问的任意普通文件
- gRPC 不会把转换结果安装到本地路径或 root，结果仍以内联数据或 blob 返回
- 默认限制为单 blob 4 GiB、总计 16 GiB、4096 个 blob、30 分钟 TTL，以及每个 artifact 3 MiB inline
- `--blob-dir` 在服务生命周期内使用独占锁；第二个进程不能同时使用同一目录
- 归档分页默认每页 128 条，每个请求最多 1000 条

相关参数包括 `--root`、`--restrict-paths`、`--max-blob-mib`、`--max-total-blob-mib`、`--max-blobs`、
`--blob-ttl`、`--inline-mib`、`--blob-dir` 和 `--allow-remote`。inline 上限不能超过 3
MiB。完整协议细节见[传输 API 参考](transport-api.md)。

## MCP stdio 服务

### 添加到 MCP Host

MCP 通过 stdio 作为 Host 的子进程运行，不提供 SSE、HTTP 或 Streamable HTTP 端点。如果 Host 界面要求选择传输模式，
请选择 `stdio`。不同 Host 的配置文件格式可能不同；下面是通用 JSON 示例，使用受限 root，适合作为安全的起点：

~~~json
{
  "mcpServers": {
    "meido-serialization": {
      "command": "C:\\Tools\\MeidoSerialization.exe",
      "args": [
        "mcp",
        "--root",
        "mods=C:\\Games\\COM3D2\\Mod",
        "--write-root",
        "work=C:\\MeidoWork"
      ]
    }
  }
}
~~~

完全可信的本地 Host 也可以使用最短启动方式：

~~~powershell
.\MeidoSerialization.exe mcp
~~~

| 模式           | 如何启用                                            | 读取参数                    | 写入参数                                  | 访问边界                         |
|----------------|-----------------------------------------------------|-----------------------------|-------------------------------------------|----------------------------------|
| `unrestricted` | 不传任何路径相关参数                                | `path`                      | `output_path`                             | 进程账号有权限访问的任意普通文件 |
| `restricted`   | 任意 `--root`、`--write-root` 或 `--restrict-paths` | `root_id` + `relative_path` | `output_root_id` + `output_relative_path` | 仅限已配置 root                  |

`--root` 只读；`--write-root` 可写，也可作为输入读取。只指定 `--restrict-paths` 而不配置 root 时，会有意拒绝所有文件访问。stdout
只写 MCP 协议消息，诊断日志写入 stderr。

### MCP 工具

| 工具                          | 用途                                                            |
|-------------------------------|-----------------------------------------------------------------|
| `meido.detect_file`           | 识别格式 ID、版本、表示形式和文件元数据                         |
| `meido.inspect_file`          | 把大小合理的原生文件转换成 inline 编辑 JSON，便于查看           |
| `meido.validate_editing_json` | 使用 Schema 与原生 serializer 验证 inline 或文件形式的编辑 JSON |
| `meido.convert_file`          | 转换原生/编辑 JSON，并原子安装主文件                            |
| `meido.list_archive`          | 返回一页有上限的精确归档条目名                                  |
| `meido.extract_archive_entry` | 把一个精确条目提取到已授权的目标位置                            |

`--max-result-mib` 默认 2 MiB，限制 inspect/list 的 inline 结果；更大的 JSON 文档应使用
`meido.convert_file`。`--max-write-mib` 默认 512 MiB，用于限制主文件输出。写入会先暂存并校验大小与 SHA-256；
安装失败时会回滚。

`meido.validate_editing_json` 接受文件位置或 inline `editing_json`，提供 inline JSON 时其 input schema 会要求同时提供
`name`。`meido.convert_file` 由 `target` 决定输入必须持有的 representation：`target=editing_json` 读取原生游戏文件，
`target=native` 读取编辑 JSON 文档。`meido.list_archive` 在 input schema 中公开 `page_size` 边界，越界时报错，并以
`page_size` 返回实际生效的值。

### MCP 资源、Prompt 与 portable editing skill

| 入口                                 | 返回内容                                                                                       |
|--------------------------------------|------------------------------------------------------------------------------------------------|
| `meido://capabilities`               | 当前文件系统模式、root ID、可写 root、限制、格式能力、Schema/Guide 元数据以及 MCP 格式支持边界 |
| `meido://schemas/{format_id}`        | 编辑 JSON 的精确 Draft 2020-12 结构协议                                                        |
| `meido://guides/{format_id}`         | 字段目录、语义证据、编辑角色、风险、不变量、命令和 value set                                   |
| `meido://skills/editing/{format_id}` | portable Markdown 编辑流程，以及当前文件系统模式对应的写入策略                                 |
| `meido.edit_format`                  | 把编辑目标与渲染后的 skill 组合，并内嵌完整 Schema 和 Guide 的 Prompt                          |

这里的 portable skill 是 MCP `text/markdown` 资源，不是自动安装到 Codex 或 MCP Host 中的插件。只读取 skill 也不能替代
Schema 与 Guide：skill 定义保留、验证和写入流程，Schema 给出精确 JSON 结构，Guide 给出经审阅的字段语义。`meido.edit_format`
对普通调用方最方便，因为一次 Prompt 结果会同时返回 skill 文本、完整 Schema 与完整 Guide。这个 Prompt 只准备编辑上下文，不会自行修改文件。

认证数据按作用范围拆开：

| 范围                                 | 值或 claim                                 | 含义                                                 |
|--------------------------------------|--------------------------------------------|------------------------------------------------------|
| 文件级 `format_verification.level`   | `serialization_verified`、`schema_only`    | 表示整个文件的序列化契约已知，或目前只有生成出的结构 |
| 字段 `verification.serialization`    | `status: verified`、`authority: ai\|human` | 已核对格式、位置或读写方式，不表示游戏含义已知       |
| 字段 `verification.source_semantics` | `status: verified`、`authority: ai\|human` | 已对照游戏源码确认用途或消费路径，并包含序列化认证   |
| 字段 `verification.game_behavior`    | `status: verified`、`authority: ai\|human` | 已根据实际游戏运行观察确认行为                       |

`schema_only` 不是认证，因此使用 `authority: generated`。字段的空 `verification` 对象表示仅由 Schema
派生：必须保留其值，不能根据名称猜测行为。`field_coverage` 只是数量汇总，不能提升任何字段。Schema
也保存同一套模型，根节点使用 `x-meido-format-verification`，经过描述的属性使用
`x-meido-verification`。

下面这个例子表示字段已经完成源码认证，但还没有实际游戏行为认证：

```json
{
  "format_verification": {
    "level": "serialization_verified",
    "authority": "ai"
  },
  "field_coverage": {
    "total": 42,
    "serialization_verified": 42,
    "source_verified": 8,
    "game_behavior_verified": 0,
    "schema_derived": 0
  },
  "fields": [
    {
      "json_path": "/example",
      "verification": {
        "serialization": {"status": "verified", "authority": "ai"},
        "source_semantics": {"status": "verified", "authority": "ai"}
      }
    }
  ]
}
```

skill 要求模型或客户端按以下顺序操作：

1. 读取 `meido://capabilities`，选择同时具有 `has_editing_schema` 和 `has_format_guide` 的格式
2. 读取并核对 Schema 与 Guide，包括二者一致的 `schema_id`
3. 识别并 inspect 真实输入，不要用默认值重新构造整个文档
4. 只完成用户要求的修改，并保留顺序、重复项、null/空集合区别、整数宽度、raw 字段、ID、哈希、未知新字段和 base64 bytes
5. 遵守已审阅的 `edit_role`、不变量、命令顺序和 `value_set_refs`，不要编造游戏常量
6. 把完整文档提交给 `meido.validate_editing_json`
7. 只有验证成功后才转换回原生格式，并遵守 skill 中动态写入的当前 write policy
8. 把视觉与行为正确性留给游戏内验证；Schema/原生验证无法证明 Unity 中的实际效果

`meido.edit_format` 必填 `format_id` 和 `objective`。MCP 协议中的 Prompt 没有 input schema，因此这两个必填参数声明在 Prompt
自身的参数列表中。可选路径参数随当前模式变化：

| 模式           | 可选的输入/输出 Prompt 参数                                                      |
|----------------|----------------------------------------------------------------------------------|
| `unrestricted` | `input_path`、`output_path`                                                      |
| `restricted`   | `input_root_id`、`input_relative_path`、`output_root_id`、`output_relative_path` |

受限 MCP Host 的目标示例：

~~~text
Prompt: meido.edit_format
format_id: com3d2.menu
objective: 只修改菜单显示名称，并保留所有无关命令
input_root_id: mods
input_relative_path: menu/parts/example.menu
output_root_id: work
output_relative_path: menu/parts/example.menu
~~~

`com3d2.arc`、`com3d2.tex` 这类 native-only/detect-only 格式不会提供编辑 Schema、Guide、skill 或 edit Prompt 流程。应先发现
capabilities，不要猜测资源 URI。公开的格式列表就是 MCP 的完整支持集：`format_support_boundary` 说明不在其中的文件类型永远不会
经 MCP 检测、转换、校验或列出，`cli_only_operations` 则列出只能用命令行完成的转换，例如 `.nei` 的 CSV 转换、贴图与 Sprite
的图片导出、Mesh/AnimationClip 的 glTF 导出、AudioClip 提取，以及整包封装与解包。

## 从源码构建

~~~powershell
git clone https://github.com/MeidoPromotionAssociation/MeidoSerialization.git
Set-Location MeidoSerialization
go build -o MeidoSerialization.exe .
~~~

其他常用命令：

~~~powershell
.\MeidoSerialization.exe version
.\MeidoSerialization.exe completion powershell
.\MeidoSerialization.exe <命令> --help
~~~

---

---

# 日本語

# MeidoSerialization コマンドラインツール

_AI Translated / AI 翻訳_

MeidoSerialization CLI は、リポジトリの COM3D2/CM3D2 および KCES シリアライザーを通常のファイルコマンドとして提供し、バージョン管理された
protobuf/gRPC サービスと MCP stdio サーバーも公開します。単一ファイルとディレクトリの再帰処理の両方に対応します。
完全な形式一覧は[メイン README](../README.md#対応形式)を参照してください。

変換後の JSON がコンパクト形式になるか整形済みになるかは、元の形式によって異なります。空白は編集契約に含まれないため、読みやすくする目的で
JSON formatter を使用できます。対応形式であれば、この CLI が生成したファイルを
[COM3D2 MOD EDITOR V2](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR)
で開くこともできます。

## ダウンロードと必要環境

- 一般ユーザーは [GitHub Releases](https://github.com/MeidoPromotionAssociation/MeidoSerialization/releases) からビルド済み
  Windows 実行ファイルをダウンロードできます
- ソースからのビルドには `../go.mod` と同じ Go 1.26.5 以降が必要です
- COM3D2 TEX と画像の相互変換には ImageMagick 7 以降が必要で、`magick` を `PATH` から実行できるようにしてください

以下はすべて PowerShell の例です。`../MeidoSerialization.exe` を現在のディレクトリに置いた場合を想定して `.\` を付けています。
`PATH` に追加済みであれば省略できます。空白を含むパスは、パス全体をダブルクォートで囲んでください。

## 最初に試す操作

### よく使う変換

どのコマンドを選ぶか迷った場合は、まず次の例を使用してください。

~~~powershell
# ゲームのネイティブファイル -> 同じディレクトリの編集用 JSON
.\MeidoSerialization.exe convert2json .\example.menu
# 出力：.\example.menu.json

# 編集用 JSON -> 同じディレクトリのネイティブファイル
.\MeidoSerialization.exe convert2mod .\example.menu.json
# 出力：.\example.menu

# 入力から変換方向を自動選択
.\MeidoSerialization.exe convert .\example.menu
.\MeidoSerialization.exe convert .\example.menu.json

# 形式が不明な場合は、変更前に内容から判定
.\MeidoSerialization.exe determine --strict .\unknown_file
~~~

通常、変換結果は入力ファイルの隣に書き込まれ、派生した出力名と同名の既存ファイルを
置き換える場合があります。重要なゲームデータを編集する前にバックアップしてください。安全な一連の作業例は次のとおりです。

~~~powershell
# 1. 元ファイルをバックアップ
Copy-Item .\body.menu .\body.menu.bak

# 2. 判定された形式を確認
.\MeidoSerialization.exe determine --strict .\body.menu

# 3. 編集用 JSON に変換
.\MeidoSerialization.exe convert2json .\body.menu

# 4. body.menu.json を使い慣れたエディターで変更
notepad .\body.menu.json

# 5. ネイティブ形式へ戻す（既定では body.menu に書き込み）
.\MeidoSerialization.exe convert2mod .\body.menu.json
~~~

主な既定出力名：

| 入力例                 | コマンド            | 既定の出力                                                |
|------------------------|---------------------|-----------------------------------------------------------|
| `example.menu`         | `convert2json`      | `example.menu.json`                                       |
| `example.menu.json`    | `convert2mod`       | `example.menu`                                            |
| `texture.tex`          | `convert2image`     | `texture.png`                                             |
| `image.png`            | `convert2tex`       | `image.tex`                                               |
| `Texture2D\my_tex.png` | `convert2texture2d` | ネイティブ KCES `my_tex.tex`                              |
| `body.mmesh`           | `convert2gltf`      | `body.glb`                                                |
| `dress.model`          | `convert2gltf`      | その `.mmesh` の skeleton・skin・morph を含む `dress.glb` |
| `dress.glb`            | `gltf2model`        | `dress.model` と `dress.mmesh`                            |
| `voice.audioclip.mskces`      | `convert2audio`     | シグネチャに応じて `voice.ogg`、`.wav`、または `.fsb`     |
| `table.nei`            | `convert2csv`       | `table.csv`                                               |
| `table.csv`            | `convert2nei`       | `table.nei`                                               |
| `example.arc`          | `unpackArc`         | `example.arc_unpacked\`                                   |
| `example.ct`           | `convert`           | `example.ct.json`                                         |
| `example.aba`          | `unpackAba`         | `example.aba_unpacked\`                                   |
| `example.aba`          | `genCt`             | `example.ct`                                              |

`.mmesh` に対する `convert2gltf` は geometry だけを出力します。その mesh を参照する `.model` がある場合は、そちらを変換してください。`.model`
なら `.mmesh` を自動的に読み込み、`.mmesh` 自体には保存されていない skeleton、bone weight、morph target、material
名を含めて出力します。詳細は
[KCES Model、Mesh、AnimationClip、AudioClip](#kces-modelmeshanimationclipaudioclip) を参照してください。

`.undressdat` と同名の `.undresspdat` は一組で扱ってください。ゲームは両方を読み込み、どちらかが欠けると
めくり設定全体を中断するため、その下着はめくり動作が一切ない状態で読み込まれます。片方だけを変換または
pack した場合は注意が表示されます。

### ディレクトリの一括変換

ファイルの代わりにディレクトリを渡すと、一致するファイルを再帰的に処理します。

~~~powershell
# ディレクトリ以下の対応ネイティブ編集形式をすべて JSON に変換
.\MeidoSerialization.exe convert2json .\mods

# ネイティブ KCES .dbconf だけを変換
.\MeidoSerialization.exe convert2json --type dbconf .\mods

# .menu 編集 JSON だけをネイティブ形式に戻す
.\MeidoSerialization.exe convert2mod --type menu.json .\editing

# 認識可能な全ファイルを内容ベースで厳密に判定
.\MeidoSerialization.exe determine --strict .\mods
~~~

多くの専用ディレクトリコマンドは worker pool を使用します。不正なファイルがある場合、
そのエラーを表示して残りの処理を続けますが、一括処理が終わるとコマンドは非ゼロで終了するため、失敗したバッチが成功として扱われることはありません。汎用 `convert`
はディレクトリを順番に処理します。混在した入力には便利ですが、専用コマンドより遅くなります。

native ファイルとそこから書き出した image や CSV が同じディレクトリにある場合、両方が上書きされるのは想定どおりの動作であり、双方向コマンドの意義でもあります。`convert`
は置き換えるファイル本来の形式で書き戻すため、base name が同じ `.png` と `.tex` は互いを壊さず一貫した組に収束し、同じ base name
を持つ native Texture2D はすべて同じ内容で書き込まれます。`.nei` と `.csv`、`.menu` と `.menu.json`
も同様です。並び順が先のファイルがその組の内容を決めるため、両者の内容がすでに食い違っている場合、もう一方の変更は失われます。必ずバックアップしてください。

ディレクトリ内では、`convert` はまず suffix で image の候補を絞ってから ImageMagick に問い合わせるため、ファイルごとに
ImageMagick を起動することはありません。suffix は image に見えても ImageMagick が読めないファイルは「image
ではない」ものとして扱われ、バッチ全体を失敗させることなくスキップされます。単一ファイルは ImageMagick
自身が判定し、`--type image` を使えばディレクトリでも網羅できます。

## ファイル変換コマンド

### ネイティブ形式と編集用 JSON

| コマンド                                    | 用途                                                                       |
|---------------------------------------------|----------------------------------------------------------------------------|
| `convert2json <ファイルまたはディレクトリ>` | 対応する COM3D2/KCES ネイティブデータを隣接する編集用 JSON に変換          |
| `convert2mod <ファイルまたはディレクトリ>`  | 末尾の `.json` を除き、編集用 JSON をネイティブ形式に再エンコード          |
| `convert <ファイルまたはディレクトリ>`      | ネイティブ ↔ JSON、TEX ↔ 画像、NEI ↔ CSV を自動選択、または単一 ARC を展開 |
| `determine <ファイルまたはディレクトリ>`    | ゲーム、ファイル形式、表現、シグネチャ、バージョン、サイズを表示           |

例：

~~~powershell
# COM3D2
.\MeidoSerialization.exe convert2json .\body.menu
.\MeidoSerialization.exe convert2json .\body.mate
.\MeidoSerialization.exe convert2mod .\body.mate.json

# KCES パーツ、物理、コライダーペイロード
.\MeidoSerialization.exe convert2json .\parts\hair.menuassets
.\MeidoSerialization.exe convert2json .\physics\default_hairf.dbconf
.\MeidoSerialization.exe convert2mod .\physics\default_hairf.dbconf.json

# KCES コンテナーおよび状態ファイル
.\MeidoSerialization.exe convert2json .\character.perset
.\MeidoSerialization.exe convert2json .\system.dat
.\MeidoSerialization.exe convert2json .\catalog.ct

# 単独の Unity ネイティブオブジェクト。ファイル内蔵の TypeTree は JSON envelope に保持
.\MeidoSerialization.exe convert2json .\Texture2D\body.tex
.\MeidoSerialization.exe convert2mod .\Texture2D\body.tex.json
~~~

COM3D2 TEX の画像変換には `convert2image` を使用してください。
`.aba` の展開には `unpackAba` を使用します。汎用 `convert` も `.arc` を展開しますが、`unpackArc` は並列処理するため大量の場合は高速です。

### 画像と COM3D2 TEX

~~~powershell
# COM3D2 TEX -> PNG（既定）
.\MeidoSerialization.exe convert2image .\texture.tex

# COM3D2 TEX -> ImageMagick が対応する別の形式
.\MeidoSerialization.exe convert2image .\texture.tex --format webp

# KCES ネイティブ Texture2D -> PNG または DDS
# PNG は正立です。DDS は Unity のブロックデータをそのまま透過するため、下から上への行順のままです
.\MeidoSerialization.exe convert2image .\Texture2D\body.tex --format png
.\MeidoSerialization.exe convert2image .\Texture2D\body.tex --format dds

# KCES ネイティブ Sprite -> PNG のみ
.\MeidoSerialization.exe convert2image .\Sprite\icon.tex --format png

# 画像 -> COM3D2 TEX（既定では PNG ペイロードを保持）
.\MeidoSerialization.exe convert2tex .\texture.png

# DXT 圧縮 TEX。--compress は force-PNG を自動的に無効化
.\MeidoSerialization.exe convert2tex .\texture.png --compress

# PNG または JPEG -> ネイティブ KCES Texture2D（インライン RGBA32 として再構築）
.\MeidoSerialization.exe convert2texture2d .\my_texture.png

# 同上。ただし 1×1 までの完全な mip chain を強制生成
.\MeidoSerialization.exe convert2texture2d .\my_texture.png --mipmap full

# 同上。ただし可逆な RGBA32 ではなく DXT1 または DXT5 を書き出す
.\MeidoSerialization.exe convert2texture2d .\my_texture.png --compress
~~~

`convert2tex` は通常 TEX 1010 を書き出します。有効な隣接 `.uv.csv` に 1011 atlas rectangle がある場合のみ 1011 を生成します。詳細は
[TEX 1011 FAQ](../README.md#tex-ファイルのバージョン-1011-について)を参照してください。
`--forcePng=false` も明示的に指定できますが、`--compress` が優先されます。

画像の出力時に、CLI は `.tex` の内容から COM3D2 の TEX、KCES の Texture2D、Sprite を判別します。
`convert2tex` は COM3D2 TEX を書き出し、`convert2texture2d` は KCES の Texture2D を再構築します。
PNG や JPEG に `convert` を実行すると、同名の Texture2D があれば更新し、同名のファイルがなければ COM3D2 TEX を生成します。
Sprite の上書きを防ぐため、`convert` はプレビュー画像をスキップします。見た目を変えるには参照先の Texture2D を編集してください。

`--mipmap` は再構築後のテクスチャの mip chain を制御します。既定の `auto` は上書きしようとしているファイルが
宣言しているレベル数を引き継ぎ、`none` は単一レベルを強制し、`full` は 1×1 までの完全な chain を生成します。`auto`
で検出できない場合はすべて単一レベルとして扱われ、対象が存在しない・読み出せない・解析できないの 3 通りを含みます。mip
chain は常に編集後のピクセルから box filter で再生成されます。元の各レベルは編集前の画像を表しており、基準レベルが
変われば成立しなくなるためです。レベル数が新しいピクセルサイズの上限を超える場合は上限に丸められます。汎用 `convert`
コマンドは常に `auto` を使います。

`--compress` は可逆な RGBA32 ではなく DXT1 または DXT5 を書き出します。半透明のピクセルがある場合は DXT5、
それ以外は DXT1 を選びます。どちらの経路も同じ規則で mip chain を生成するため、圧縮の有無で mip の内容は
変わりません。

#### Sprite の編集

Sprite オブジェクト自体はピクセルを保持しないため、`convert2image` は Sprite に対して一方向であり、画像から Sprite への変換コマンドもありません。展開すると
3 つの Unity オブジェクトは別々のファイルになります。

| ファイル                      | Unity オブジェクト       | 内容                                                                |
|-------------------------------|--------------------------|---------------------------------------------------------------------|
| `Sprite\icon.tex`          | Sprite（213）            | rect、pivot、border、レンダーデータキー、レンダーメッシュ、物理形状 |
| `SpriteAtlas\pack.partsatlas` | SpriteAtlas（687078895） | `m_RenderDataMap`、つまり atlas 内での各 sprite の位置              |
| `Texture2D\sactx-*.texture2d.mskces` | Texture2D（28）          | ピクセル                                                            |

Sprite の見た目を変更するには、参照先の Texture2D を編集して再パックしてください。`Sprite/*.tex` と `.partsatlas`
はバイト単位でそのまま透過されるため、sprite のメタデータと atlas のマッピングは一切変化しません。

~~~powershell
.\MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files
.\MeidoSerialization.exe convert2image .\aba_files\Texture2D\sactx-0-512x512-BC7-pack.partsatlas-05ad4a72.texture2d.mskces
# ファイル名とピクセルサイズを保ったまま PNG をその場で編集します
.\MeidoSerialization.exe convert2texture2d .\aba_files\Texture2D\sactx-0-512x512-BC7-pack.partsatlas-05ad4a72.png
.\MeidoSerialization.exe packAba .\aba_files -o my_mod
~~~

制約は 4 点あります。

- **ファイル名を変えないでください。** PathID は正規化されたファイルパスのハッシュであるため、atlas から texture への PPtr
  はファイル名だけで解決されます。`convert2texture2d` が同じ基本名の既存 `.tex` または `.texture2d.mskces`
  を上書きするのはこのためであり、別名のファイルを作ると参照が壊れます。
- **ピクセルサイズを変えないでください。** atlas 内の `textureRect` はすべて絶対ピクセル座標のため、リサイズするとその texture
  を共有するすべての sprite がずれます。
- **atlas texture は共有されています。** 1 枚の atlas が数百から数千の sprite を担うことが多いため、変更したい sprite
  が占める領域だけを編集してください。
- **圧縮は非可逆で、BC7 は書き戻せません。** `--compress` は DXT1 または DXT5 を書き出すため、元の BC7 より
  画質が落ちます。`convert2texture2d` は BC7 を**書き出せません**。ImageMagick に BC7 encoder がなく、Go の
  エコシステムにも使える BC7 library がないためです。したがって BC7 atlas の選択肢は 2 つだけで、可逆な RGBA32
  のまま約 4 倍に膨らませるか、DXT5 に圧縮して元に近いサイズと引き換えに画質を落とすかです。どちらも mipmap は
  失われません。既定の `--mipmap auto` が上書きするファイルのレベル数を引き継ぎ、公式の atlas texture はすべて
  `m_MipCount` が 1 でそもそも mipmap を持たないためです。chain を持つ texture（DXT1 や DXT5 の背景など）は
  レベル数を保ったまま、編集後のピクセルから再生成されます。

atlas を経由せず Texture2D を直接参照する Sprite にも同じ規則が当てはまりますが、共有の問題はありません。編集用の PNG
はディレクトリに残しておいて構いません。`packAba` は派生ファイルとして認識してスキップします。

### KCES Model、Mesh、AnimationClip、AudioClip

これらのコマンドは、KCES `.model` ファイルと、埋め込み TypeTree を持つ単独の Unity ネイティブオブジェクトを処理します。後者は通常本ライブラリで ABA
から展開したファイルです。

~~~powershell
# Model と参照先 .mmesh -> skeleton・skin・morph を含む完全な binary glTF 2.0（既定）
# KCES 固有フィールドは kcesModel extras に保存され、逆変換で復元されます
.\MeidoSerialization.exe convert2gltf .\TextAsset\dress.model

# glTF または GLB -> KCES .model と .mmesh
.\MeidoSerialization.exe gltf2model .\dress.glb -o .\out

# 単独の Mesh または AnimationClip -> binary glTF 2.0（既定）
# .mmesh は geometry のみです。この mesh を参照する .model がある場合は上の .model を変換してください
.\MeidoSerialization.exe convert2gltf .\Mesh\body.mmesh
.\MeidoSerialization.exe convert2gltf .\dance.anm

# data URI を埋め込んだ JSON glTF
.\MeidoSerialization.exe convert2gltf .\Mesh\body.mmesh --format gltf

# AudioClip のエンコード済み音声を、変換せずに抽出
.\MeidoSerialization.exe convert2audio .\AudioClip\voice.audioclip.mskces

# ディレクトリ以下の一致する全オブジェクトを一括出力
.\MeidoSerialization.exe convert2gltf .\unpacked
.\MeidoSerialization.exe convert2audio .\unpacked
~~~

モデル変換は双方向です：

convert2gltf は、.model と同じディレクトリ、またはその親ディレクトリにある Mesh フォルダ内から .mmesh を検索します。

gltf2model は公式の Unity 2022.3 ネイティブ Mesh を書き出し、そのまま ABA に再パックできます。

<br>
convert2gltf は .mmesh ではなく、.model に対して使用してください。

.mmesh は Unity の Mesh リソース単体であり、直接変換して得られる glTF にはスケルトン（ボーン）、スキンウェイト、シェイプキー（モーフ）、マテリアル名、および UV1 〜 UV7 が含まれません。

ボーンの階層構造、モーフの差分データ、マテリアル名はすべて .model 内に保存されています。

.mmesh に対して convert2gltf を使用すると、単一ボーンのスキンメッシュが出力されますが、これはプレビュー用途専用です。

.mmesh に対して convert2gltf を実行すると、代わりに model に対して変換を行うよう促す警告メッセージが表示されます。

<br>
Blender インポート時の注意事項：

glTF インポーターの Bones & Skin（ボーンとスキン）パネルで、必ず Guess Original Bind Pose（元のバインドポーズを推測）のチェックを外し、Bone Dir（ボーン方向）を "Temperance" または "Best Guess" に設定してください。これにより八面体ボーン（Octahedral）が得られます。

gltf2model で再エクスポートした際の精度（ボーンを編集する必要がない場合）がビューポートでの表示よりも重要な場合のみ、Bone Dir を "Blender" のままにしてください。これにより最も正確なデータが得られ、各関節は意図的に小さな多面体球として表示されます。また、関節の少ないアクセサリ等の場合、スケルトンの残りのノードは十字軸のエンプティ（Empty）としてインポートされます。

Guess Original Bind Pose のチェックを外す必要があるのは、KCES のバインドポーズが体型スケールが適用されたスケルトン下でベイクされており、ノードの静止姿勢（レストポーズ）とは異なるためです。Blender がバインドポーズを逆算する際にスケール成分を破棄してしまうため（衣装モデルではほぼすべてのノードが関節として機能します）、チェックが入ったままだとスケルトン全体が崩れてしまいます。

<br>
Blender エクスポート時の注意事項：

Blender の glTF エクスポーターは既定でシェイプキー（モーフターゲット）のタンジェントを出力せず、手動で有効にしない限りメッシュの TANGENT 属性自体も破棄します。モーフの法線とタンジェントを往復で保持したい場合は、Data パネルで Tangents（タンジェント）と Shape Key Tangents（シェイプキーのタンジェント）を有効にし、Shape Key Normals（シェイプキーの法線）のチェックを入れたままにしてください。

モーフの法線やタンジェントが失われた glb でも変換と読み込みは可能です。gltf2model は欠落した差分を 0 で補い、配列長を v_index と揃えます。これはゲームの TMorphSkin.FixBlendValues が要求する形です。ただし 0 の差分になるためそのモーフは法線とタンジェントを動かさなくなります。シェーディングを重視する場合は上記のオプションを有効にしてください。

KCES 内蔵の **Export to COM3D2.5** は、`SkinnedMeshRenderer` がモデルのルートオブジェクトの直接の子であることを要求します。Blender がメッシュを Armature ノードの下に配置すると、従来の `gltf2model` はその階層を維持するため、モデルは読み込めても `ExportCM.ExportModel` が null のバイト配列を `WriteExportData` に渡していました。**この問題は v2.5.2 で修正されました。** このバージョン以降は入れ子のメッシュに独立したルート階層のレンダラーノードを追加し、`modelName` をその一意な名前に更新します。元のノード、親子関係、Armature のスケール、スキンのジョイントは保持されます。この階層の修正に追加の Blender 設定や CLI オプションは必要ありません。既存のモデルを修復するには、v2.5.2 以降のツールで `.model` に `convert2gltf` を実行し、生成した glb に `gltf2model` を実行してから再パックしてください。

追加したルート階層のレンダラーノードは、KCES がエクスポートする COM3D2.5 の `.model` にも書き込まれます。`CreateModel` は `modelName` が指すノードに `SkinnedMeshRenderer` を追加し、`ExportCM3D2ModelBinary` はそのレンダラーノードと保持された通常の Transform ノードを変換リストに収集します。そのため、この修正を適用したモデルには変換レコードが 1 件追加されます。追加ノードの変換は恒等変換で、元のボーン階層とスキンのバインド関係は保持されるため、この追加レコードは通常の使用に影響しません。

<br>
マテリアルについて：

KCES の .model は COM3D2 とは異なりマテリアルデータ自体を含んでおらず、マテリアルファイル名（xxx.mate）のみが含まれています。.mate ファイルは .materialassets コンテナ内にアーカイブされており、各エントリには crc_dress044_shoe.mate のような仮想ファイル名と、ゲーム固有のシェーダーパラメータおよびテクスチャ参照が含まれています。

convert2gltf は各サブメッシュに対して名前のみのダミー（プレースホルダー）マテリアルを出力します。マテリアルの詳細なデータを編集する場合は、対応する .materialassets 内の .mate を編集してください。

ご注意：マテリアルデータが含まれないことは、UV が含まれないことを意味するわけではありません。UV は通常通り指定可能です。Blender では、マテリアルスロットが SubMesh の順序に対応しており、面をどのマテリアルスロットに割り当てるかが SubMesh 分割の基準となります。面を別のマテリアルスロットに割り当ててエクスポートすると、そのスロットのマテリアル名を持つ独立した SubMesh になります。

テクスチャ座標は位置によって対応付けられます。Blender の UV Maps リストの順序に従って TEXCOORD_0 〜 TEXCOORD_7 としてエクスポートされ、Unity の UV0 〜 UV7 に対応します。レイヤーの名前自体は関係ありません。

メインテクスチャは常に最初のレイヤー（UV0）をサンプリングします。その他の UV グループの用途は、対応する .mate で指定されたシェーダーによって決まります。公式モデルを改造する際は、UV レイヤーの数と順序を変更しないようにしてください。

glTF と Unity 間の V 軸の反転は、両方向で自動的に処理されます。Blender 上でテクスチャをプレビューしたい場合は、convert2image を使用して解凍した Texture2D を画像ファイルに変換し、Blender シェーダーの Base Color（ベースカラー）に接続してください。プレビュー用のノードが .glb に再エクスポートされることはありません。

ゲーム内のテクスチャを実際に変更する場合は convert2texture2d を使用し、マテリアルパラメータを変更する場合は .materialassets を編集します。

つまり、Blender 側のマテリアルの具体的なシェーダー、カラー、テクスチャなどのデータは無効ですが、UV、マテリアルの順序、マテリアルの命名 は意味を持ちます。

以下の詳細にも注意してください：

convert2gltf が書き出す .glb ファイルの extras セクションにある kcesModel には、マテリアル名リストのコピーが保存されています。gltf2model は完全な相互変換を保証するため、このコピーを優先して使用します。

しかし、Blender が再エクスポートを行う際、デフォルトではドキュメントレベルの extras が破棄されます。そのため、Blender で編集した後はマテリアルスロットの名前が基準となります。この時、すべてのマテリアルに名前が設定されている必要があり、名前のないマテリアルは拒否されます。

<br>
本質的に .glb と .model + .mmesh の間の相互変換は、フォーマット定義に従ったそのままの変換に過ぎません。編集後にどのような結果になるかは保証できず、ゼロから新しいモデルを作成することも恐らく不可能です（未検証）。詳細なモデル編集には専用の Blender プラグインの登場を待つ必要があります（これについては対応できません）。

<br>
アニメーションのエクスポートは、Transform パスを含む明示的な回転、位置、スケール、およびオイラー曲線をサポートしています。

オーディオのエクスポートは、OGG、WAV、または FSB5 のデータシグネチャに基づいて拡張子を選択し、既存のエンコードデータを抽出するだけであり、別のエンコードへの変換は行いません。

### NEI と CSV

~~~powershell
.\MeidoSerialization.exe convert2csv .\table.nei
.\MeidoSerialization.exe convert2nei .\table.csv
.\MeidoSerialization.exe convert2nei .\table.csv --format kces
~~~

NEI のセルテキストには 2 種類のエンコーディングがあり、コンテナ自体はどちらであるかを示す情報を持ちません。したがって
その表を読むゲームが基準となり、COM3D2 は Shift-JIS（CP932）として、KCES は UTF-8 としてセルをデコードします。
`convert2csv` はセルのバイト内容からエンコーディングを判定するため、どちらのゲームの表も正しくデコードできますが、CSV
には元のゲームの痕跡が残りません。

そのため `convert2nei` では、その表をどのゲームが読むのかを外部から指定する必要があります。既定では上書きしようとしている
.nei の形式を引き継ぐため、往復変換では元のままになります。対象のファイルがまだ存在しない場合は COM3D2 にフォールバック
します。KCES 用の表を作る場合は `--format kces` を指定してください。指定を誤るとゲーム内で文字化けします。

`--format` は上記の推論を表す `auto`、Shift-JIS の表を表す `com3d2`、UTF-8 の表を表す `kces` を受け付けます。汎用
`convert` コマンドも同じ値を受け付けます。

ASCII のみの表はエンコーディングの手がかりを持たないため、読み込み時は Shift-JIS として報告されます。ASCII では両者の
バイト列が同一なので影響はありません。

CSV は RFC 4180 形式いカンマ区切りで、BOM 付き UTF-8 として読み書きされます。選択したエンコーディングで表現できない
文字がある場合、`convert2nei` は黙って置換せずエラーにします。

### CRC3D3 の MessagePack テーブル

~~~powershell
.\MeidoSerialization.exe convert .\csv\cast_data.neimp
.\MeidoSerialization.exe convert .\csv\cast_data.neimp.json
~~~

`.neimp` は `.nei` の MessagePack 後継形式です。payload は MessagePack-CSharp の object graph で、Lz4BlockArray 圧縮も
可能です。中身は `null`、bool、符号なし整数、`float32`、文字列、配列、マップだけです。`convert` はファイルの隣に
`<名前>.neimp.json` を書き出して読み戻し、`determine` は CRC3D3 の `neimp` 形式として報告します。`convert2json` と `convert2mod` も同じ組み合わせを受け付けます。
gRPC と MCP では `crc3d3.neimp` という format ID で公開されます。

JSON は値ツリーをそのまま出力したもので、外側の wrapper はありません。公開 schema もこのコンテナ契約だけを記録します。可逆性を保つ規則は 2 つです。正規の十進整数
として書かれたマップキーは整数キーとして書き戻され、`float32` の最短表記と一致する数値は単精度のまま、それ以外は `double`
として書き出されます。

## アーカイブコマンド

### COM3D2 ARC

| コマンド                                  | 用途                                        |
|-------------------------------------------|---------------------------------------------|
| `listArc <ファイル>`                      | 保存されている全パスを一覧表示              |
| `unpackArc <ファイルまたはディレクトリ>`  | ARC 全体を展開                              |
| `packArc <ディレクトリ>`                  | 相対ディレクトリ構造を保持して ARC にパック |
| `extractArc <ファイルまたはディレクトリ>` | 拡張子または正確なパス/名前で選択して抽出   |

~~~powershell
# 一覧表示と完全展開
.\MeidoSerialization.exe listArc .\game.arc
.\MeidoSerialization.exe unpackArc .\game.arc
.\MeidoSerialization.exe unpackArc .\game.arc -o .\game_files

# ディレクトリを再パック。既定の出力は <ディレクトリ名>.arc
.\MeidoSerialization.exe packArc .\game_files
.\MeidoSerialization.exe packArc .\game_files -o .\custom.arc

# すべての .menu を抽出
.\MeidoSerialization.exe extractArc .\game.arc --ext menu

# アーカイブ内の正確なパスで一つを抽出
.\MeidoSerialization.exe extractArc .\game.arc --file menu\parts\body.menu -o .\selected

# ファイル名だけを指定する場合、ARC 内で一意であることが必要
.\MeidoSerialization.exe extractArc .\game.arc --file body.menu
~~~

`--ext` と `--file` のどちらか一つだけを必ず指定します。`--file` は単一 ARC 専用で、ARC
ディレクトリには使用できません。まず保存された完全パスを照合し、ファイル名だけの
場合は大文字小文字を区別せず照合します。重複名があれば誤抽出を避けるため拒否します。暗号化 ARC は未対応です。

### KCES CT と ABA

| コマンド                                 | 用途                                                         |
|------------------------------------------|--------------------------------------------------------------|
| `listCt <ファイルまたはディレクトリ>`    | CT/VirtualDirectory 内の仮想ファイルを一覧表示               |
| `genCt <ファイルまたはディレクトリ>`     | .aba ファイルから対応する .ct catalog を生成                 |
| `listAba <ファイルまたはディレクトリ>`   | Unity オブジェクトの PathID、型、サイズ、名前を一覧表示      |
| `unpackAba <ファイルまたはディレクトリ>` | 対応 UnityFS asset を型別ディレクトリへ抽出                  |
| `packAba <ディレクトリ>`                 | 通常のリソースディレクトリを走査して対応する ABA + CT を生成 |

~~~powershell
# CT
.\MeidoSerialization.exe listCt .\my_mod.ct
.\MeidoSerialization.exe genCt .\my_mod.aba

# ABA
.\MeidoSerialization.exe listAba .\my_mod.aba
.\MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files

# .\aba_files の親ディレクトリに my_mod.aba と my_mod.ct を生成
.\MeidoSerialization.exe packAba .\aba_files -o my_mod
~~~

`packAba --output`（`-o`）は出力先ディレクトリや完全なファイル名ではなく、「出力ベース名」です。省略時は入力ディレクトリ名を使用します。packer
はライブラリの canonical Unity 2022.3.35f1 レイアウトを対象にします。暗号化された `abap` bundle は判定できますが、復号できません。

`.ct` はルックアップテーブル（catalog と ExtensionNameList）なので、ディレクトリへは展開しません。閲覧には
`listCt` や `inspectKcesCatalog` を、編集には `.ct` を編集可能な `.ct.json` envelope と相互変換する `convert`
コマンドを使用してください。

**バージョン 2.6.0 では、`unpackAba` で展開する[単体 Unity オブジェクト](native-unity-object.md#日本語)の命名規則を変更しました。**
`Mesh/body.mmesh` や `Material/body.material.mskces` などの `MSKCESO1` ファイルは `--type mskces` で、
対応する編集用 JSON は `--type mskces.json` で絞り込めます。`TextAsset/dress.model` などのゲームファイルは元の名前を保持します。

### KCES MOD 編集ワークフロー

`packAba` はディレクトリ内容から packing manifest を自動的に構築し、`genCt` は既存の `.aba` から catalog
を再生成します。テクスチャを編集するには、PNG に変換して編集した後、再パックが変更を取り込めるように
ネイティブ Texture2D へ変換し直します。

~~~powershell
.\MeidoSerialization.exe unpackAba .\my_mod.aba -o .\aba_files
.\MeidoSerialization.exe convert2image .\aba_files\Texture2D\my_texture.tex
# my_texture.png を編集した後、ネイティブ Texture2D をその場で再構築
.\MeidoSerialization.exe convert2texture2d .\aba_files\Texture2D\my_texture.png
.\MeidoSerialization.exe packAba .\aba_files -o my_mod
~~~

`convert2texture2d` は元のファイル名とピクセルサイズを保つ必要があり、常にインライン RGBA32 として再構築し、
既定では元の mip レベル数を引き継ぎます。その理由と、同じ経路で Sprite を変更する方法は
[Sprite の編集](#sprite-の編集)を参照してください。

KCES 1.34.5 は `<aba名>.menuassets` または `<aba名>.materialassets` という名前のファイルからのみパーツ container
を読み込み、その名前を小文字で登録されたエントリと大文字小文字を区別して比較します。そのため `-o` に渡す出力名は
すべて小文字であり、パッケージ内の container ファイル名と一致している必要があります（container 側の名前を変更しても
構いません）。また既存のファイルと同じ名前にはできません。`-o` を指定せずに解凍ディレクトリをパックする場合、
既定の出力名は `.aba_unpacked` サフィックスを取り除いて元の名前を維持します。`packAba` は次の場合に警告を出力します。

- 出力名がすべて小文字でない場合
- `.menuassets` または `.materialassets` の名前が出力名と一致しない場合
- ゲームが決して検索できない `.materialassets` エントリがある場合。マテリアルの `fileName` は `.mate` で終わり
  小文字である必要があります。ゲームは拡張子のない検索名に `.mate` を付けてから大文字小文字を無視してハッシュ化
  しますが、保存されている ID はファイル名を大文字小文字を区別してハッシュ化した値だからです

`packAba` と `genCt` は既定の catalog metadata（`catalogType` Parts、`packageType` Plugin、priority 0）を書き込みます。
metadata をカスタマイズするには、生成された `.ct` を JSON envelope 経由で編集します。

~~~powershell
.\MeidoSerialization.exe convert .\my_mod.ct        # my_mod.ct.json を生成
# catalogType、packageType、priority、subName などの catalog フィールドを編集
.\MeidoSerialization.exe convert .\my_mod.ct.json   # my_mod.ct へ書き戻し
~~~

`inspectKcesCatalog` は CT 内の `AssetBundleCatalog` と `ExtensionNameList` を表示します。

~~~powershell
.\MeidoSerialization.exe inspectKcesCatalog .\existing_mod.ct
~~~

## 共通フィルター

`--strict`（`-s`）は名前と拡張子だけでなく内容も検査して、type filter と `determine`
を実行します。`--type`（`-t`）はディレクトリ操作を一つのネイティブ形式またはその編集 JSON 形式に限定します。

~~~powershell
# 先頭のドットは省略可能
.\MeidoSerialization.exe convert2json --type .menu .\mods

# ネイティブのみ
.\MeidoSerialization.exe convert2json --type dbconf .\mods

# 編集 JSON のみ
.\MeidoSerialization.exe convert2mod --type dbconf.json .\editing

# 内容ベースで厳密に照合
.\MeidoSerialization.exe determine --strict --type preset .\presets
~~~

主なフィルターには COM3D2 形式（`menu`、`mate`、`pmat`、`col`、`phy`、`psk`、
`anm`、`model`、`preset`、`tex`、`nei`、`arc`、`bytes`）、汎用形式 （`image`、`csv`）、KCES 形式（`mskces`、`menuassets`、`materialassets`、
`pmatassets`、
`dbconf`、`dbcol`、`db2conf`、`dsbconf`、`dsb2conf`、`dslconf`、
`dsl2conf`、`dslcol`、`ikcol`、`ikcol.bytes`、`limbcol`、`hitcheck`、
`undressdat`、`undresspdat`、`nson`、`ct`、`aba`、`bridge_session`、
`brd`、`enm`、`sad`、`system`、`paths`、`maid_collider`）、CRC3D3 形式（`neimp`）があります。

現在のビルドに登録されている正確な flags は
`.\MeidoSerialization.exe <コマンド> --help` で確認してください。

## gRPC サーバー

### ローカルサーバーの起動

~~~powershell
# 完全に信頼できる local client 向け unrestricted convenience mode
.\MeidoSerialization.exe serve grpc --listen 127.0.0.1:50051

# restricted root-ID mode
.\MeidoSerialization.exe serve grpc `
  --listen 127.0.0.1:50051 `
  --root mods=C:\Games\COM3D2\Mod
~~~

`--root` と `--restrict-paths` のどちらも指定しない場合、server は `FILESYSTEM_MODE_UNRESTRICTED` を報告し、server-local の
`input.path` を受け付けます。いずれかを指定すると `FILESYSTEM_MODE_RESTRICTED` になり、direct path は拒否され、local file
は configured root を使う必要があります。root なしの `--restrict-paths` は server-local file input をすべて拒否しますが、inline
と blob input は引き続き利用できます。

バージョン管理されたサービス名は
`meido.serialization.v1.SerializationService` です。server reflection と標準 gRPC health service
が有効です。[grpcurl](https://github.com/fullstorydev/grpcurl) がインストール済みなら、次のコマンドで discovery を確認できます。

~~~powershell
grpcurl -plaintext 127.0.0.1:50051 list
grpcurl -plaintext -d '{}' 127.0.0.1:50051 meido.serialization.v1.SerializationService/GetCapabilities
~~~

次の例は、同じ file を convenience mode と restricted mode で判定します。

~~~powershell
# convenience mode：gRPC server machine 上の absolute path
grpcurl -plaintext `
  -d '{"input":{"path":"C:\\Games\\COM3D2\\Mod\\menu\\sample.menu"}}' `
  127.0.0.1:50051 meido.serialization.v1.SerializationService/Detect

# restricted mode：公開 root ID と、その root の下の path
grpcurl -plaintext `
  -d '{"input":{"file":{"rootId":"mods","relativePath":"menu\\sample.menu"}}}' `
  127.0.0.1:50051 meido.serialization.v1.SerializationService/Detect
~~~

登録 RPC：

| RPC                                  | 用途                                                                              |
|--------------------------------------|-----------------------------------------------------------------------------------|
| `GetCapabilities`                    | filesystem mode、root ID、format、limit、Schema/Guide metadata を検出             |
| `GetFormatSchema`                    | 変換可能な形式の Draft 2020-12 編集 JSON Schema を返す                            |
| `GetFormatGuide`                     | Schema に対応する、ソース確認済み semantic Guide を返す                           |
| `Detect`                             | ネイティブまたは編集 JSON artifact を判定                                         |
| `Convert`                            | ネイティブ ↔ 編集 JSON を変換                                                     |
| `Validate`                           | 公開 Schema、cross-field rule、ネイティブ serializer validation を実行            |
| `Upload`、`Download`、`DeleteBlob`   | process-local かつ TTL 制限付きの大容量一時 blob を管理                           |
| `ListArchive`、`ExtractArchiveEntry` | ARC、CT/VirtualDirectory、ABA、`.asset_bg`、`.asset_scene` をページングまたは抽出 |

入力 artifact は、ファイル名付き inline bytes、server 発行 blob ID、unrestricted `path`、または restricted
`file { root_id, relative_path }` のいずれか一つだけを使用します。KCES の独立 Unity オブジェクトは完全な
`MSKCESO1` コンテナです。収まらない結果は blob reference になります。

主なセキュリティおよびストレージ動作：

- root flag なしでは unrestricted mode になり、`path` は absolute、または server process の current directory からの relative path を使用できます
- `--root id=ディレクトリ` は繰り返し指定でき、read-only で、自動的に restricted mode を選択します
- `--restrict-paths` は restricted mode を明示的に選択し、direct `path` input を拒否します
- root-relative path は absolute path、`..`、volume name を使用できず、選択 root の外へ出られません
- 既定の listener は `127.0.0.1:50051` です
- loopback 以外には `--allow-remote` が必要ですが、TLS、authentication、authorization は追加されません。unrestricted mode
  と組み合わせると、remote client は server process account が許可する任意の regular file を読み取れます
- gRPC は local path や root に conversion output を install せず、result は inline または blob のままです
- 既定値は blob ごとに 4 GiB、合計 16 GiB、4096 blobs、TTL 30 分、artifact ごとに inline 3 MiB です
- `--blob-dir` はサーバー実行中に排他 lock され、二つ目の process は同じディレクトリを使用できません
- archive page は既定 128 entries、1 request あたり最大 1000 entries です

関連 flags は `--root`、`--restrict-paths`、`--max-blob-mib`、`--max-total-blob-mib`、`--max-blobs`、
`--blob-ttl`、`--inline-mib`、`--blob-dir`、`--allow-remote` です。inline 上限は 3 MiB を超えられません。完全な仕様は
[Transport API リファレンス](transport-api.md)を参照してください。

## MCP stdio サーバー

### MCP Host への追加

MCP は stdio を通じて Host の子プロセスとして実行され、SSE、HTTP、Streamable HTTP エンドポイントは提供しません。Host
の画面で転送モードの選択を求められた場合は、`stdio` を選択してください。設定形式は Host ごとに異なります。次の一般的な
JSON は restricted root を使用する推奨開始設定です。

~~~json
{
  "mcpServers": {
    "meido-serialization": {
      "command": "C:\\Tools\\MeidoSerialization.exe",
      "args": [
        "mcp",
        "--root",
        "mods=C:\\Games\\COM3D2\\Mod",
        "--write-root",
        "work=C:\\MeidoWork"
      ]
    }
  }
}
~~~

完全に信頼できるローカル Host では、最短の起動方法も使用できます。

~~~powershell
.\MeidoSerialization.exe mcp
~~~

| モード         | 選択方法                                                | 読み取り引数                | 書き込み引数                              | 境界                                                        |
|----------------|---------------------------------------------------------|-----------------------------|-------------------------------------------|-------------------------------------------------------------|
| `unrestricted` | path 関連 flag なし                                     | `path`                      | `output_path`                             | server process account がアクセスできるすべての通常ファイル |
| `restricted`   | `--root`、`--write-root`、`--restrict-paths` のいずれか | `root_id` + `relative_path` | `output_root_id` + `output_relative_path` | 設定済み root のみ                                          |

`--root` は読み取り専用です。`--write-root` は書き込み可能で、入力としても読めます。root なしで `--restrict-paths`
だけを指定すると、すべてのファイルアクセスを意図的に拒否します。stdout には MCP protocol message だけを書き、diagnostic
log は stderr に出力します。

### MCP tools

| Tool                          | 用途                                                                         |
|-------------------------------|------------------------------------------------------------------------------|
| `meido.detect_file`           | format ID、version、representation、file metadata を判定                     |
| `meido.inspect_file`          | 適度なサイズのネイティブファイルを inline 編集 JSON に変換して確認           |
| `meido.validate_editing_json` | inline または file-based 編集 JSON を Schema と native serializer で検証     |
| `meido.convert_file`          | ネイティブ/編集 JSON を変換し、primary file を atomic install |
| `meido.list_archive`          | 正確な archive entry name を制限付きの一ページとして返す                     |
| `meido.extract_archive_entry` | 一つの正確な entry を許可済み destination へ抽出                             |

`--max-result-mib` の既定値は 2 MiB で、inspect/list の inline result を制限します。より大きい JSON には
`meido.convert_file` を使用します。`--max-write-mib` は primary output を制限し、既定値は 512 MiB です。書き込みは
staging 後に size と SHA-256 を確認し、install に失敗すれば rollback します。

`meido.validate_editing_json` は file location または inline `editing_json` を受け付け、inline JSON を渡す場合は input
schema が `name` を必須にします。`meido.convert_file` は `target` から input が持つべき representation を決めます。
`target=editing_json` は native game file を読み、`target=native` は編集 JSON document を読みます。
`meido.list_archive` は `page_size` の境界を input schema に公開し、範囲外の値を拒否し、実際に適用された値を
`page_size` として返します。

### MCP resources、Prompt、portable editing skill

| Entry point                          | 戻り値                                                                                                                       |
|--------------------------------------|------------------------------------------------------------------------------------------------------------------------------|
| `meido://capabilities`               | 現在の filesystem mode、root ID、writable root、limit、format capability、Schema/Guide metadata、MCP format support boundary |
| `meido://schemas/{format_id}`        | 編集 JSON の正確な Draft 2020-12 構造契約                                                                                    |
| `meido://guides/{format_id}`         | field inventory、semantic evidence、edit role、risk、invariant、command、value set                                           |
| `meido://skills/editing/{format_id}` | portable Markdown 編集 workflow と現在の filesystem write policy                                                             |
| `meido.edit_format`                  | objective と rendered skill を結合し、完全な Schema と Guide を埋め込む Prompt                                               |

portable skill は MCP の `text/markdown` resource であり、Codex skill や MCP Host plugin として
自動インストールされるものではありません。skill だけを読んでも Schema と Guide の代わりにはなりません。skill は保存・検証・書き込み
workflow を定義し、Schema は正確な JSON 構造、Guide はレビュー済み field semantics を提供します。`meido.edit_format` は一つの
Prompt result に skill text、完全な Schema、完全な Guide を含むため便利です。この Prompt は context を準備するだけで、ファイルを自動編集しません。

verification data は scope ごとに分かれています。

| Scope                                  | 値または claim                             | 意味                                                                                      |
|----------------------------------------|--------------------------------------------|-------------------------------------------------------------------------------------------|
| whole-file `format_verification.level` | `serialization_verified`、`schema_only`    | ファイルの serialization contract、または生成済み構造だけが既知かを表す                   |
| field `verification.serialization`     | `status: verified`、`authority: ai\|human` | 形式、位置、read/write behavior を確認済み。ゲーム内意味は含まない                        |
| field `verification.source_semantics`  | `status: verified`、`authority: ai\|human` | ゲームソースで用途または consumption path を確認済みで、serialization verification を含む |
| field `verification.game_behavior`     | `status: verified`、`authority: ai\|human` | 実際のゲーム実行観察で behavior を確認済み                                                |

`schema_only` は認証ではないため `authority: generated` を使用します。field の空の `verification` object は
Schema 由来だけという意味です。値を保持し、名前から挙動を推測しないでください。`field_coverage` は件数の
summary で、field を昇格させるものではありません。Schema には root の
`x-meido-format-verification` と property の `x-meido-verification` として同じ model が入ります。

次の例は source semantics まで確認済みですが、実ゲームでの behavior observation はまだありません。

```json
{
  "format_verification": {
    "level": "serialization_verified",
    "authority": "ai"
  },
  "field_coverage": {
    "total": 42,
    "serialization_verified": 42,
    "source_verified": 8,
    "game_behavior_verified": 0,
    "schema_derived": 0
  },
  "fields": [
    {
      "json_path": "/example",
      "verification": {
        "serialization": {"status": "verified", "authority": "ai"},
        "source_semantics": {"status": "verified", "authority": "ai"}
      }
    }
  ]
}
```

skill が model/client に要求する順序：

1. `meido://capabilities` を読み、`has_editing_schema` と `has_format_guide` を持つ形式を選択
2. Schema と Guide を読み、`schema_id` が一致することを確認
3. default から文書を再構築せず、実際の入力を detect/inspect
4. 指定された変更だけを行い、順序、重複、null/empty の差、integer width、raw field、ID、hash、未知の future data、base64 bytes
   を保持
5. review 済み `edit_role`、invariant、command ordering、`value_set_refs` に従い、game constant を創作しない
6. 完全な文書を `meido.validate_editing_json` に送信
7. validation 成功後のみネイティブ形式へ変換し、skill に動的に追加された write policy に従う
8. 見た目や動作の正しさはゲーム内で検証する。Schema/native validation は Unity での結果を保証しない

`meido.edit_format` は `format_id` と `objective` が必須です。MCP protocol の Prompt には input schema が無いため、これらの
必須 parameter は Prompt 自身の引数リストで宣言されます。任意の path 引数は現在の mode によって変わります。

| モード         | 任意の input/output Prompt 引数                                                  |
|----------------|----------------------------------------------------------------------------------|
| `unrestricted` | `input_path`、`output_path`                                                      |
| `restricted`   | `input_root_id`、`input_relative_path`、`output_root_id`、`output_relative_path` |

restricted MCP Host での objective 例：

~~~text
Prompt: meido.edit_format
format_id: com3d2.menu
objective: メニュー表示名だけを変更し、無関係なすべてのコマンドを保持する
input_root_id: mods
input_relative_path: menu/parts/example.menu
output_root_id: work
output_relative_path: menu/parts/example.menu
~~~

`com3d2.arc` や `com3d2.tex` などの native-only/detect-only 形式は、編集 Schema、Guide、skill、edit Prompt workflow
を提供しません。resource URI を推測せず、capabilities から discovery してください。公開された format list が MCP の完全な
support set です。`format_support_boundary` は list に無い file type が MCP 経由で detect、convert、validate、list
されないことを示し、`cli_only_operations` は command line だけが行う変換、たとえば `.nei` の CSV 変換、texture と Sprite の
image 書き出し、Mesh/AnimationClip の glTF 書き出し、AudioClip の抽出、container 全体の pack/unpack を列挙します。

## ソースからビルド

~~~powershell
git clone https://github.com/MeidoPromotionAssociation/MeidoSerialization.git
Set-Location MeidoSerialization
go build -o MeidoSerialization.exe .
~~~

その他の便利なコマンド：

~~~powershell
.\MeidoSerialization.exe version
.\MeidoSerialization.exe completion powershell
.\MeidoSerialization.exe <コマンド> --help
~~~
