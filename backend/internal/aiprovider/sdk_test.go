package aiprovider

import (
	"slices"
	"testing"
)

func TestChatCompletionsURL(t *testing.T) {
	t.Parallel()
	got := ChatCompletionsURL("https://opencode.ai/zen/go/v1/")
	if got != "https://opencode.ai/zen/go/v1/chat/completions" {
		t.Fatalf("ChatCompletionsURL() = %q", got)
	}
	if got := ChatCompletionsURL(""); got != "https://api.openai.com/v1/chat/completions" {
		t.Fatalf("default ChatCompletionsURL() = %q", got)
	}
}

func TestEmbeddingsURL(t *testing.T) {
	t.Parallel()
	got := EmbeddingsURL("https://opencode.ai/zen/go/v1/")
	if got != "https://opencode.ai/zen/go/v1/embeddings" {
		t.Fatalf("EmbeddingsURL() = %q", got)
	}
	if got := EmbeddingsURL(""); got != "https://api.openai.com/v1/embeddings" {
		t.Fatalf("default EmbeddingsURL() = %q", got)
	}
}

func TestIsLLM(t *testing.T) {
	t.Parallel()
	if !IsLLM(SDKOpenAI) || !IsLLM(SDKOpenRouter) || !IsLLM(SDKMistral) {
		t.Fatal("openai, openrouter, and mistral should be LLM SDKs")
	}
	for _, sdk := range []string{SDKGoogleVision, SDKDocling, "unknown"} {
		if IsLLM(sdk) {
			t.Fatalf("%s should not be an LLM SDK", sdk)
		}
	}
}

// TestSDKCapabilities is one table over every SDK, because the three predicates
// are read together at the create handler, the environment parser and the
// readiness check.
func TestSDKCapabilities(t *testing.T) {
	t.Parallel()
	tests := []struct {
		sdk         string
		needsKey    bool
		needsURL    bool
		needsModel  bool
		local       bool
		defaultBase string
		alias       string
	}{
		{SDKOpenAI, true, false, true, false, "https://api.openai.com/v1", "OpenAI"},
		{SDKAnthropic, true, false, true, false, "https://api.anthropic.com/v1", "Anthropic"},
		{SDKOpenRouter, true, false, true, false, "https://openrouter.ai/api/v1", "OpenRouter"},
		{SDKMistral, true, false, true, false, "https://api.mistral.ai/v1", "Mistral"},
		{SDKGoogleVision, true, false, false, false, "", "Google Cloud Vision"},
		{SDKDocling, false, true, false, true, "http://docling:5001", "Docling"},
		{SDKTavily, true, false, true, false, "https://api.tavily.com", "Tavily"},
		// Built in: no address, no key, and an OCR model naming its engine.
		{SDKLemmaryLocalAI, false, false, true, true, "", "Lemmary Local AI"},
		// An unrecognised or empty SDK must fall on the side that still demands
		// a key, because every call site reads RequiresAPIKey rather than the key.
		{"tesseract", true, false, true, false, "", "tesseract"},
		{"", true, false, true, false, "", ""},
		{"  ", true, false, true, false, "", "  "},
	}
	for _, tc := range tests {
		t.Run(tc.sdk, func(t *testing.T) {
			if got := RequiresAPIKey(tc.sdk); got != tc.needsKey {
				t.Errorf("RequiresAPIKey(%q) = %v, want %v", tc.sdk, got, tc.needsKey)
			}
			if got := RequiresBaseURL(tc.sdk); got != tc.needsURL {
				t.Errorf("RequiresBaseURL(%q) = %v, want %v", tc.sdk, got, tc.needsURL)
			}
			if got := RequiresOCRModel(tc.sdk); got != tc.needsModel {
				t.Errorf("RequiresOCRModel(%q) = %v, want %v", tc.sdk, got, tc.needsModel)
			}
			if got := IsLocalOCR(tc.sdk); got != tc.local {
				t.Errorf("IsLocalOCR(%q) = %v, want %v", tc.sdk, got, tc.local)
			}
			if got := DefaultBaseURL(tc.sdk); got != tc.defaultBase {
				t.Errorf("DefaultBaseURL(%q) = %q, want %q", tc.sdk, got, tc.defaultBase)
			}
			if got := DefaultAlias(tc.sdk); got != tc.alias {
				t.Errorf("DefaultAlias(%q) = %q, want %q", tc.sdk, got, tc.alias)
			}
		})
	}
}

func TestEverySDKInValidSDKsIsValid(t *testing.T) {
	t.Parallel()
	for _, sdk := range ValidSDKs {
		if !ValidSDK(sdk) {
			t.Errorf("ValidSDK(%q) = false but it is in ValidSDKs", sdk)
		}
	}
	if ValidSDK("tesseract") || ValidSDK("") {
		t.Error("unknown and empty SDKs should not validate")
	}
}

// The environment parser's "needs a model" error enumerates these rather than
// naming google_vision from memory.
func TestModellessOCRSDKsMatchesRequiresOCRModel(t *testing.T) {
	t.Parallel()
	want := map[string]bool{SDKGoogleVision: true, SDKDocling: true}
	got := map[string]bool{}
	for _, sdk := range ModellessOCRSDKs() {
		got[sdk] = true
	}
	if len(got) != len(want) {
		t.Fatalf("ModellessOCRSDKs() = %v", ModellessOCRSDKs())
	}
	for sdk := range want {
		if !got[sdk] {
			t.Errorf("%s reads a document without a model but is not listed", sdk)
		}
	}
}

func TestProviderConfigured(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		provider Provider
		want     bool
	}{
		{"hosted with a key", Provider{SDK: SDKMistral, APIKey: "k"}, true},
		{"hosted without a key", Provider{SDK: SDKMistral, BaseURL: "https://api.mistral.ai/v1"}, false},
		{"local with an address", Provider{SDK: SDKDocling, BaseURL: "http://docling:5001"}, true},
		{"local without an address", Provider{SDK: SDKDocling}, false},
		{"nothing at all", Provider{}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.provider.Configured(); got != tc.want {
				t.Errorf("Configured() = %v, want %v", got, tc.want)
			}
		})
	}
}

// The local SDK is the one that embeds without chatting, which is why CanEmbed
// is asked rather than IsLLM.
func TestLocalSDKEmbedsWithoutChatting(t *testing.T) {
	t.Parallel()
	if !ValidSDK(SDKLocalEmbeddings) {
		t.Fatal("local must be a valid SDK")
	}
	if IsLLM(SDKLocalEmbeddings) {
		t.Fatal("local cannot serve extraction or chat and must not read as an LLM")
	}
	if !CanEmbed(SDKLocalEmbeddings) {
		t.Fatal("local must be able to serve the embedding binding")
	}
}

// ValidSDK is not the question OCR asks: `local` is a valid SDK and a useless
// OCR provider, and the mismatch would only surface on the first upload.
func TestCanOCR(t *testing.T) {
	t.Parallel()
	// docling belongs in this list as much as google_vision does.
	for _, sdk := range []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKMistral, SDKGoogleVision, SDKDocling} {
		if !CanOCR(sdk) {
			t.Fatalf("CanOCR(%q) = false", sdk)
		}
	}
	// Both deny-arms, because CanOCR defaults to true: an SDK missing from the
	// switch is offered for OCR and fails on the first uploaded document.
	if CanOCR(SDKLocalEmbeddings) {
		t.Fatal("a local embeddings endpoint cannot read a document")
	}
	if CanOCR(SDKTavily) {
		t.Fatal("a web-search API cannot read a document")
	}
}

// CanWebSearch is an allow-list, so the interesting half is everything it
// refuses: no SDK that chats, embeds or reads a document searches the web.
func TestCanWebSearch(t *testing.T) {
	t.Parallel()
	if !CanWebSearch(SDKTavily) {
		t.Fatal("CanWebSearch(tavily) = false")
	}
	for _, sdk := range []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKMistral, SDKOpenCode, SDKChatGPT, SDKGoogleVision, SDKDocling, SDKLocalEmbeddings, "unknown", ""} {
		if CanWebSearch(sdk) {
			t.Errorf("CanWebSearch(%q) = true", sdk)
		}
	}
	if IsLLM(SDKTavily) || CanEmbed(SDKTavily) {
		t.Fatal("tavily serves neither a model nor embeddings")
	}
}

// The messages that enumerate SDKs are derived from the predicates. These
// assert the derivation, not the wording.
func TestSDKListsMatchTheirPredicates(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		got  []string
		want []string
	}{
		"llm":       {LLMSDKs(), []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKMistral, SDKOpenCode, SDKChatGPT}},
		"embedding": {EmbeddingSDKs(), []string{SDKOpenAI, SDKOpenRouter, SDKMistral, SDKLocalEmbeddings, SDKLemmaryLocalAI}},
		"ocr":       {OCRSDKs(), []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKGoogleVision, SDKMistral, SDKOpenCode, SDKChatGPT, SDKDocling, SDKLemmaryLocalAI}},
		// The environment lists are the same minus chatgpt, whose credential
		// is minted by signing in, and the built-in provider, whose licences
		// are accepted in Admin: neither can be seeded from a file.
		"env llm":       {EnvLLMSDKs(), []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKMistral, SDKOpenCode}},
		"env ocr":       {EnvOCRSDKs(), []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKGoogleVision, SDKMistral, SDKOpenCode, SDKDocling}},
		"env embedding": {EnvEmbeddingSDKs(), []string{SDKOpenAI, SDKOpenRouter, SDKMistral, SDKLocalEmbeddings}},
		"web search":    {WebSearchSDKs(), []string{SDKTavily}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if !slices.Equal(tc.got, tc.want) {
				t.Fatalf("%s SDKs = %v, want %v", name, tc.got, tc.want)
			}
		})
	}
	// Every valid SDK serves at least one binding, or it is unreachable.
	for _, sdk := range ValidSDKs {
		if !IsLLM(sdk) && !CanEmbed(sdk) && !CanOCR(sdk) && !CanWebSearch(sdk) {
			t.Errorf("%s is a valid SDK that no binding accepts", sdk)
		}
	}
}

func TestCanEmbed(t *testing.T) {
	t.Parallel()
	for _, sdk := range []string{SDKOpenAI, SDKOpenRouter, SDKMistral, SDKLocalEmbeddings} {
		if !CanEmbed(sdk) {
			t.Fatalf("CanEmbed(%q) = false", sdk)
		}
	}
	// Google Vision reads documents; it has no /embeddings endpoint at all.
	if CanEmbed(SDKGoogleVision) || CanEmbed("unknown") || CanEmbed("") {
		t.Fatal("google_vision, an unknown SDK and an empty SDK cannot embed")
	}
	// The three that chat without embedding: no catalogue among them has an
	// embedding model, and none of the endpoints serves /embeddings.
	for _, sdk := range []string{SDKAnthropic, SDKOpenCode, SDKChatGPT} {
		if !IsLLM(sdk) {
			t.Errorf("IsLLM(%q) = false; this case is only interesting for an LLM SDK", sdk)
		}
		if CanEmbed(sdk) {
			t.Errorf("CanEmbed(%q) = true; it serves no /embeddings", sdk)
		}
	}
}

// A sidecar on the compose network has nobody to authenticate to, so an empty
// key there is a complete configuration. Provider.Configured turns that into
// "reachable" by asking for the address instead.
func TestRequiresAPIKey(t *testing.T) {
	t.Parallel()
	for _, sdk := range []string{SDKLocalEmbeddings, SDKDocling} {
		if RequiresAPIKey(sdk) {
			t.Fatalf("RequiresAPIKey(%q) = true; a sidecar has no account behind it", sdk)
		}
	}
	for _, sdk := range []string{SDKOpenAI, SDKAnthropic, SDKOpenRouter, SDKMistral, SDKGoogleVision, SDKTavily} {
		if !RequiresAPIKey(sdk) {
			t.Fatalf("RequiresAPIKey(%q) = false", sdk)
		}
	}

	if !(Provider{SDK: SDKLocalEmbeddings, BaseURL: "http://embeddings:80/v1"}).Configured() {
		t.Fatal("a keyless local provider with an address is fully configured")
	}
	if (Provider{SDK: SDKLocalEmbeddings}).Configured() {
		t.Fatal("a local provider with no address is half a configuration")
	}
	if (Provider{SDK: SDKOpenAI}).Configured() {
		t.Fatal("a keyless openai provider is half a configuration")
	}
	if !(Provider{SDK: SDKOpenAI, APIKey: "sk-test"}).Configured() {
		t.Fatal("a keyed openai provider is configured")
	}
	if (Provider{SDK: SDKOpenAI, APIKey: "   "}).Configured() {
		t.Fatal("whitespace is not a credential")
	}
}

func TestDefaultBaseURLLocalPointsAtTheSidecar(t *testing.T) {
	t.Parallel()
	// Kept in step with SDK_DEFAULT_BASE.local in the frontend.
	if got := DefaultBaseURL(SDKLocalEmbeddings); got != "http://embeddings:80/v1" {
		t.Fatalf("DefaultBaseURL(local) = %q", got)
	}
	if got := DefaultAlias(SDKLocalEmbeddings); got != "Local embeddings" {
		t.Fatalf("DefaultAlias(local) = %q", got)
	}
}
