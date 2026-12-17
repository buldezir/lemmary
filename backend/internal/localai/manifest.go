package localai

import (
	_ "embed"
	"runtime"
)

// Job is what an installed model does.
type Job string

const (
	JobOCR   Job = "ocr"
	JobEmbed Job = "embed"
)

// Licence names terms an admin has to accept before an asset is downloaded.
type Licence string

const (
	LicenceGemma Licence = "gemma"
	LicenceOCRia Licence = "ocria"
)

// Model ids, as the provider's static catalogue names them.
const (
	ModelEmbeddingGemma = "embeddinggemma-300m"
	ModelTesseract      = "tesseract"
	ModelOCRiaNano      = "ocria-nano"
)

// File is one download. A plain file lands at Path inside its asset's
// directory; an archive (Path empty) is a .tar.gz whose members, with Strip cut
// off the front, are unpacked into Into, keeping only those that start with one
// of Keep (all of them when Keep is empty).
type File struct {
	URL    string
	Size   int64
	SHA256 string
	Path   string
	Strip  string
	Keep   []string
	Into   string
}

// Asset is a set of files installed, verified and replaced as one, in Dir under
// LOCAL_AI_DIR.
type Asset struct {
	ID      string
	Dir     string
	Licence Licence
	Files   []File
}

// Model is one entry of the catalogue and the assets it runs on.
type Model struct {
	Job    Job
	ID     string
	Assets []string
}

// Terms is a licence as it was accepted: the version and, where the full text
// is shown, its sha256, so a changed text asks again.
type Terms struct {
	ID      Licence
	Version string
	URL     string
	SHA256  string
}

const (
	llamaBuild   = "b11936"
	litVersion   = "2.23.0"
	ortVersion   = "1.31.1"
	ocriaVersion = "1.5.0"
	tessdataRev  = "87416418657359cb625c412a48b6e1d6d41c29bd"
	ocriaBase    = "https://huggingface.co/llamaindex/OCRia-nano/resolve/v" + ocriaVersion + "/"
)

//go:embed licences/ocria-nano-1.5.0.txt
var ocriaLicenceText string

// OCRiaLicenceText is shown in full before an admin accepts it.
func OCRiaLicenceText() string { return ocriaLicenceText }

var Licences = []Terms{
	{ID: LicenceGemma, Version: "2026-04-01", URL: "https://ai.google.dev/gemma/terms"},
	{
		ID:      LicenceOCRia,
		Version: ocriaVersion,
		URL:     "https://huggingface.co/llamaindex/OCRia-nano/raw/v" + ocriaVersion + "/LICENSE",
		SHA256:  "f1cee1fc810a9ba0553df347ca1238eb43efb4c9c87f590a8b17a06af6dcfd46",
	},
}

var Models = []Model{
	{Job: JobEmbed, ID: ModelEmbeddingGemma, Assets: []string{"llama", "embeddinggemma"}},
	{Job: JobOCR, ID: ModelTesseract, Assets: []string{"lit", "tessdata"}},
	{Job: JobOCR, ID: ModelOCRiaNano, Assets: []string{"lit", "ocria"}},
}

// Assets is the download table for this platform. Version bumps edit only
// assetsFor; a var so a test can serve fakes instead.
var Assets = assetsFor(runtime.GOOS, runtime.GOARCH)

// llamaKeep is llama-server and what it loads, out of a tarball that also
// carries every other llama.cpp tool. libggml covers the CPU backends it picks
// from at run time, and Metal on a Mac. The list is part of an asset's
// fingerprint: editing an entry makes every install of that platform download
// llama-server again.
func llamaKeep(goos string) []string {
	if goos == "darwin" {
		return []string{
			"llama-server", "libllama-server-impl.", "libllama-common.", "libllama.",
			"libmtmd.", "libggml", "LICENSE",
		}
	}
	return []string{
		"llama-server", "libllama-server-impl.so", "libllama-common.so", "libllama.so",
		"libmtmd.so", "libggml", "LICENSE",
	}
}

// ortLib is the ONNX Runtime library lit loads, as its release names it.
func ortLib(goos string) string {
	if goos == "darwin" {
		return "libonnxruntime." + ortVersion + ".dylib"
	}
	return "libonnxruntime.so." + ortVersion
}

// assetsFor knows Linux on amd64 and arm64, and macOS on Apple silicon, the
// only Mac the macOS app is built for.
func assetsFor(goos, arch string) []Asset {
	llama := File{Size: 22507813, SHA256: "0f282ebb74d49b7ae5f7abec15ec974f9062d29796cc6088d4325bac8232cf92",
		URL: "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaBuild + "/llama-" + llamaBuild + "-bin-ubuntu-x64.tar.gz"}
	lit := File{Size: 12953202, SHA256: "1e44e0bc7ac2d48dac786b5dda45a61cfce4918bcbb5fed1728dcd733ec6872c",
		URL: "https://github.com/buldezir/lemmary/releases/download/runtime-lit-v" + litVersion + "/lit-" + litVersion + "-linux-amd64.tar.gz"}
	ort := File{Size: 11413655, SHA256: "c849e36a1ef3e22d4ff217b9d1ce4a3cf5b9467b975610913ae959ad5b16bdc9",
		URL:   "https://github.com/microsoft/onnxruntime/releases/download/v" + ortVersion + "/onnxruntime-linux-x64-" + ortVersion + ".tgz",
		Strip: "onnxruntime-linux-x64-" + ortVersion + "/lib/"}
	u8 := true
	if arch == "arm64" {
		llama = File{Size: 18251747, SHA256: "a0044b8783d3683da36f96312547c96e4b4be559998e374926d2272f9a436cce",
			URL: "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaBuild + "/llama-" + llamaBuild + "-bin-ubuntu-arm64.tar.gz"}
		lit = File{Size: 11993992, SHA256: "f472c4a641d0fa8f49a2c4fd7dc960709d27a24b1f6a895862be450ed6f397fb",
			URL: "https://github.com/buldezir/lemmary/releases/download/runtime-lit-v" + litVersion + "/lit-" + litVersion + "-linux-arm64.tar.gz"}
		ort = File{Size: 10332381, SHA256: "5317505e2da99be65f8e2775ba3c2afd6d2961fd78aba1bd8f56159f48820c78",
			URL:   "https://github.com/microsoft/onnxruntime/releases/download/v" + ortVersion + "/onnxruntime-linux-aarch64-" + ortVersion + ".tgz",
			Strip: "onnxruntime-linux-aarch64-" + ortVersion + "/lib/"}
		// The uint8 recognisers are only loaded on x86-64.
		u8 = false
	}
	if goos == "darwin" {
		llama = File{Size: 16331814, SHA256: "21f835a2af2aa06345f10e3d8f054c1d94a6e7932401d9752e512b6a9133e845",
			URL: "https://github.com/ggml-org/llama.cpp/releases/download/" + llamaBuild + "/llama-" + llamaBuild + "-bin-macos-arm64.tar.gz"}
		lit = File{Size: 11312916, SHA256: "c2f395feb20130b645464f5760c654c7d8b4f1b9e51240eb47479d5b6aaab862",
			URL: "https://github.com/buldezir/lemmary/releases/download/runtime-lit-v" + litVersion + "/lit-" + litVersion + "-darwin-arm64.tar.gz"}
		ort = File{Size: 36936435, SHA256: "2e1344a1926ee50eb25b38153cb6992c3567515aef0e677a1a520a1798896d6f",
			URL:   "https://github.com/microsoft/onnxruntime/releases/download/v" + ortVersion + "/onnxruntime-osx-arm64-" + ortVersion + ".tgz",
			Strip: "onnxruntime-osx-arm64-" + ortVersion + "/lib/"}
		u8 = false
	}
	llama.Strip, llama.Keep = "llama-"+llamaBuild+"/", llamaKeep(goos)
	lit.Strip = "lit-" + litVersion + "/"
	ort.Keep, ort.Into = []string{ortLib(goos)}, "runtime"

	tessdata := func(lang string, size int64, sha string) File {
		return File{Path: lang + ".traineddata", Size: size, SHA256: sha,
			URL: "https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/" + tessdataRev + "/" + lang + ".traineddata"}
	}
	ocria := []File{ort, {Path: "LICENSE", Size: 18383, SHA256: Licences[1].SHA256, URL: ocriaBase + "LICENSE"}}
	for _, f := range ocriaFiles {
		if !u8 && f.u8 {
			continue
		}
		ocria = append(ocria, File{Path: f.name, Size: f.size, SHA256: f.sha256, URL: ocriaBase + f.name})
	}

	return []Asset{
		{ID: "llama", Dir: "bin/llama-" + llamaBuild, Files: []File{llama}},
		{ID: "embeddinggemma", Dir: "models/embeddinggemma-300m-q8_0", Licence: LicenceGemma, Files: []File{{
			Path: "embeddinggemma-300M-Q8_0.gguf", Size: 333590944,
			SHA256: "b5ce9d77a3fc4b3b39ccb5643c36777911cc4eb46a66962eadfa3f5f60490d63",
			URL:    "https://huggingface.co/ggml-org/embeddinggemma-300M-GGUF/resolve/0f741b5a6585bd53aeb15cd1372c56f2a0f65e12/embeddinggemma-300M-Q8_0.gguf",
		}}},
		{ID: "lit", Dir: "bin/lit-" + litVersion, Files: []File{lit}},
		{ID: "tessdata", Dir: "tessdata", Files: []File{
			tessdata("eng", 4113088, "7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2"),
			tessdata("deu", 1525436, "19d219bbb6672c869d20a9636c6816a81eb9a71796cb93ebe0cb1530e2cdb22d"),
			tessdata("rus", 3861738, "e16e5e036cce1d9ec2b00063cf8b54472625b9e14d893a169e2b0dedeb4df225"),
		}},
		// lit looks for the package in $LITEPARSE_MODEL_DIR/ocria-nano.
		{ID: "ocria", Dir: "models/ocria-nano", Licence: LicenceOCRia, Files: ocria},
	}
}

// ocriaFiles is liteparse's own pin list for ocria-nano 1.5.0
// (crates/liteparse/src/ocr/ocria/package.rs), the files `lit models pull`
// would fetch.
var ocriaFiles = []struct {
	name   string
	size   int64
	sha256 string
	u8     bool
}{
	{"det.onnx", 1841590, "1b02389ed66947eedf208dbf8547491d8c03a929b4e17b9529a9b601a21f7f83", false},
	{"det.meta.json", 17, "ada6b3c5de0800eb43fa81dbec714d47cd2a712a22952ef23cf38c805b27350e", false},
	{"router.onnx", 159029, "daccb2e3ce3891b7cb95037ada3861e05fd288d7678d2a1e662d9483e04dd361", false},
	{"rec_latin.onnx", 4923509, "5e97fcd6a2ce80dc0dbf7f5765d1536344dd6f89bb83444861b6d9432940db10", false},
	{"rec_latin.u8.onnx", 4923509, "30cae919d054ab25a4cd161d268b3c8b54001d5a360fccb5a7c7385be3874508", true},
	{"rec_latin.charset.json", 5106, "28750343723775058ac5f5455bca5d23bd31a9f93d887ae70260e3ac029988d0", false},
	{"rec_latin.meta.json", 36, "955ab1af09fed77c7da9449693e4a1aab79ca50c9fb258a4c431e9acec0e21dd", false},
	{"rec_cjk.onnx", 5549085, "369272ef08815c473f99c54f7835ccb9efe3c30f44ae0ee140cd30cf04bfd266", false},
	{"rec_cjk.charset.json", 43274, "0e48eca81c1c0afa5a3e081fdf5fcbdc669e746e7e0a7f264e85ac76c496035b", false},
	{"rec_cjk.meta.json", 36, "955ab1af09fed77c7da9449693e4a1aab79ca50c9fb258a4c431e9acec0e21dd", false},
	{"rec_rtl.onnx", 4725018, "672586fdadcd5666887eafa9b58809644ec2e6d966884b3fcb16f2dfe6ed1637", false},
	{"rec_rtl.charset.json", 1876, "8ad9b8f6c1bdc17b42a2351948e84a73c487f5bed7f783bc5e8474efad126a80", false},
	{"rec_rtl.meta.json", 35, "1094046ecf470064c93cf757f569691e81f664fb62fbd1cbca0cc8421dd8c488", false},
	{"rec_world.onnx", 11045186, "48ecf28f1643f8a606e9fb15a523ef5480bc69d552a6fff70062262286ad588a", false},
	{"rec_world.charset.json", 11602, "ebfd39142cec3f267eda2b81b42966ac9b0f73841a52285770f4db40a016d689", false},
	{"rec_world.meta.json", 36, "955ab1af09fed77c7da9449693e4a1aab79ca50c9fb258a4c431e9acec0e21dd", false},
	{"tablenet.onnx", 25319221, "29835cbe0fb30eef1594b255fa474d2bffc261c01439dd6a6c4b8bb38aedfeba", false},
	{"tablenet_axial.bin", 1731674, "de72d28d308d8fac68c7d7277312abab36ba35a2c53fd71c79bdf6f149727921", false},
}

func findAsset(id string) (Asset, bool) {
	for _, a := range Assets {
		if a.ID == id {
			return a, true
		}
	}
	return Asset{}, false
}

// FindModel looks a catalogue entry up by job and id.
func FindModel(job Job, id string) (Model, bool) {
	for _, m := range Models {
		if m.Job == job && m.ID == id {
			return m, true
		}
	}
	return Model{}, false
}

// FindTerms returns the current terms for a licence id.
func FindTerms(id Licence) (Terms, bool) {
	for _, t := range Licences {
		if t.ID == id {
			return t, true
		}
	}
	return Terms{}, false
}

// Licences a model needs, in asset order.
func (m Model) Licences() []Licence {
	var out []Licence
	for _, id := range m.Assets {
		if a, ok := findAsset(id); ok && a.Licence != "" {
			out = append(out, a.Licence)
		}
	}
	return out
}
