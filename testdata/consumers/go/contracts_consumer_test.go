package consumer_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/connect/v2/connectproto"
	chillv4 "github.com/chill-institute/chill-contracts/v3/gen/go/chill/v4"
	chillv4connect "github.com/chill-institute/chill-contracts/v3/gen/go/chill/v4/chillv4connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestGeneratedContractsCompileForConsumer(t *testing.T) {
	folderID := int64(123)
	settings := &chillv4.UserSettings{
		Search: &chillv4.SearchSettings{
			FilterNastyResults:          true,
			SearchResultDisplayBehavior: chillv4.SearchResultDisplayBehavior_SEARCH_RESULT_DISPLAY_BEHAVIOR_FASTEST,
			SortBy:                      chillv4.SortBy_SORT_BY_SEEDERS,
			SortDirection:               chillv4.SortDirection_SORT_DIRECTION_DESC,
		},
		Catalog: &chillv4.CatalogSettings{
			MoviesSource:  chillv4.MoviesSource_MOVIES_SOURCE_IMDB_MOVIEMETER,
			TvShowsSource: chillv4.TVShowsSource_TV_SHOWS_SOURCE_NETFLIX,
		},
		Download: &chillv4.DownloadSettings{
			FolderId: &folderID,
		},
	}
	if settings.GetDownload().GetFolderId() != folderID {
		t.Fatal("expected nested settings type to expose download folder")
	}
	transfer := &chillv4.AddTransferRequest{
		Url: "magnet:?xt=urn:btih:example",
		CatalogOrigin: &chillv4.CatalogOrigin{
			Catalog: &chillv4.CatalogOrigin_MoviesSource{
				MoviesSource: chillv4.MoviesSource_MOVIES_SOURCE_TRAKT,
			},
		},
	}
	if transfer.GetCatalogOrigin().GetMoviesSource() != chillv4.MoviesSource_MOVIES_SOURCE_TRAKT {
		t.Fatal("expected transfer request to expose catalog origin")
	}

	var _ chillv4connect.UserServiceClient = chillv4connect.NewUserServiceClient(connect.NewClient(connecthttp.NewTransport(http.DefaultClient, "https://example.com")))
}

func TestCatalogSortPresenceSurvivesWireRoundTrip(t *testing.T) {
	for _, sort := range []*chillv4.CatalogSort{
		nil,
		chillv4.CatalogSort_CATALOG_SORT_UNSPECIFIED.Enum(),
		chillv4.CatalogSort_CATALOG_SORT_POPULARITY.Enum(),
		chillv4.CatalogSort_CATALOG_SORT_RELEASE_DATE_ASC.Enum(),
	} {
		original := &chillv4.CatalogSettings{Sort: sort}
		encoded, err := proto.Marshal(original)
		if err != nil {
			t.Fatal(err)
		}
		decoded := &chillv4.CatalogSettings{}
		if err := proto.Unmarshal(encoded, decoded); err != nil {
			t.Fatal(err)
		}
		if !proto.Equal(original, decoded) || (decoded.Sort == nil) != (sort == nil) {
			t.Fatalf("sort presence changed: original=%v decoded=%v", original, decoded)
		}
	}
}

func TestSearchRedesignPresenceSurvivesWireAndJSONRoundTrip(t *testing.T) {
	enabled := true
	disabled := false
	for _, test := range []struct {
		name    string
		value   *bool
		present bool
	}{
		{name: "omitted", value: nil, present: false},
		{name: "explicit true", value: &enabled, present: true},
		{name: "explicit false", value: &disabled, present: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			original := &chillv4.SearchSettings{SearchRedesign: test.value}
			if (original.SearchRedesign != nil) != test.present {
				t.Fatalf("presence before encoding = %v, want %v", original.SearchRedesign != nil, test.present)
			}
			encoded, err := proto.Marshal(original)
			if err != nil {
				t.Fatal(err)
			}
			decoded := &chillv4.SearchSettings{}
			if err := proto.Unmarshal(encoded, decoded); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(original, decoded) || (decoded.SearchRedesign != nil) != test.present {
				t.Fatalf("binary round trip changed presence: original=%v decoded=%v", original, decoded)
			}
			fromJSON := &chillv4.SearchSettings{}
			jsonPayload, err := protojson.Marshal(original)
			if err != nil {
				t.Fatal(err)
			}
			if err := protojson.Unmarshal(jsonPayload, fromJSON); err != nil {
				t.Fatal(err)
			}
			if (fromJSON.SearchRedesign != nil) != test.present {
				t.Fatalf("JSON round trip changed presence for %s: payload=%s value=%v", test.name, jsonPayload, fromJSON.SearchRedesign)
			}
			if test.present && fromJSON.GetSearchRedesign() != *test.value {
				t.Fatalf("JSON round trip changed value: got %v want %v", fromJSON.GetSearchRedesign(), *test.value)
			}
			if !test.present && fromJSON.GetSearchRedesign() {
				t.Fatal("missing value should read as disabled")
			}
		})
	}
}

func TestSearchWaitContract(t *testing.T) {
	if chillv4.SearchWait_SEARCH_WAIT_UNSPECIFIED != 0 ||
		chillv4.SearchWait_SEARCH_WAIT_ALL != 1 ||
		chillv4.SearchWait_SEARCH_WAIT_FASTEST != 2 {
		t.Fatal("search wait enum numbers changed")
	}
	requests := []struct {
		name  string
		build func(chillv4.SearchWait) proto.Message
		get   func(proto.Message) chillv4.SearchWait
	}{
		{
			name: "core",
			build: func(wait chillv4.SearchWait) proto.Message {
				return &chillv4.CoreSearchRequest{Query: "dune", Wait: wait}
			},
			get: func(message proto.Message) chillv4.SearchWait {
				return message.(*chillv4.CoreSearchRequest).GetWait()
			},
		},
		{
			name: "user",
			build: func(wait chillv4.SearchWait) proto.Message {
				return &chillv4.UserSearchRequest{Query: "dune", Wait: wait}
			},
			get: func(message proto.Message) chillv4.SearchWait {
				return message.(*chillv4.UserSearchRequest).GetWait()
			},
		},
	}
	for _, request := range requests {
		t.Run(request.name, func(t *testing.T) {
			absent := request.build(chillv4.SearchWait_SEARCH_WAIT_UNSPECIFIED)
			if got := request.get(absent); got != chillv4.SearchWait_SEARCH_WAIT_UNSPECIFIED {
				t.Fatalf("absent wait = %v, want SEARCH_WAIT_UNSPECIFIED", got)
			}
			absentJSON, err := protojson.Marshal(absent)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(absentJSON), `"wait"`) {
				t.Fatalf("absent wait should not be encoded: %s", absentJSON)
			}
			var fromOldJSON proto.Message = request.build(0)
			if err := protojson.Unmarshal([]byte(`{"query":"dune"}`), fromOldJSON); err != nil {
				t.Fatal(err)
			}
			if got := request.get(fromOldJSON); got != chillv4.SearchWait_SEARCH_WAIT_UNSPECIFIED {
				t.Fatalf("old JSON payload wait = %v, want SEARCH_WAIT_UNSPECIFIED", got)
			}
			var fromOldBinary proto.Message = request.build(0)
			if err := proto.Unmarshal(nil, fromOldBinary); err != nil {
				t.Fatal(err)
			}
			if got := request.get(fromOldBinary); got != chillv4.SearchWait_SEARCH_WAIT_UNSPECIFIED {
				t.Fatalf("old binary payload wait = %v, want SEARCH_WAIT_UNSPECIFIED", got)
			}

			for _, wait := range []chillv4.SearchWait{
				chillv4.SearchWait_SEARCH_WAIT_ALL,
				chillv4.SearchWait_SEARCH_WAIT_FASTEST,
			} {
				original := request.build(wait)
				encoded, err := proto.Marshal(original)
				if err != nil {
					t.Fatal(err)
				}
				binaryDecoded := request.build(0)
				if err := proto.Unmarshal(encoded, binaryDecoded); err != nil {
					t.Fatal(err)
				}
				if request.get(binaryDecoded) != wait {
					t.Fatalf("binary round trip wait = %v, want %v", request.get(binaryDecoded), wait)
				}
				jsonPayload, err := protojson.Marshal(original)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(jsonPayload), wait.String()) {
					t.Fatalf("JSON payload %s does not name %s", jsonPayload, wait)
				}
				jsonDecoded := request.build(0)
				if err := protojson.Unmarshal(jsonPayload, jsonDecoded); err != nil {
					t.Fatal(err)
				}
				if request.get(jsonDecoded) != wait {
					t.Fatalf("JSON round trip wait = %v, want %v", request.get(jsonDecoded), wait)
				}
				if !proto.Equal(original, binaryDecoded) || !proto.Equal(original, jsonDecoded) {
					t.Fatalf("round trip changed request: original=%v binary=%v json=%v", original, binaryDecoded, jsonDecoded)
				}
			}
		})
	}
}

func TestSearchCompletionContract(t *testing.T) {
	if chillv4.SearchCompletion_SEARCH_COMPLETION_UNSPECIFIED != 0 ||
		chillv4.SearchCompletion_SEARCH_COMPLETION_FINAL != 1 ||
		chillv4.SearchCompletion_SEARCH_COMPLETION_PARTIAL != 2 {
		t.Fatal("search completion enum numbers changed")
	}
	for _, test := range []struct {
		name       string
		completion chillv4.SearchCompletion
		encoded    bool
	}{
		{name: "absent", completion: chillv4.SearchCompletion_SEARCH_COMPLETION_UNSPECIFIED, encoded: false},
		{name: "unspecified", completion: chillv4.SearchCompletion_SEARCH_COMPLETION_UNSPECIFIED, encoded: false},
		{name: "final", completion: chillv4.SearchCompletion_SEARCH_COMPLETION_FINAL, encoded: true},
		{name: "partial", completion: chillv4.SearchCompletion_SEARCH_COMPLETION_PARTIAL, encoded: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			original := &chillv4.SearchResponse{Query: "dune"}
			if test.name != "absent" {
				original.Completion = test.completion
			}
			if got := original.GetCompletion(); got != test.completion {
				t.Fatalf("completion = %v, want %v", got, test.completion)
			}
			encoded, err := proto.Marshal(original)
			if err != nil {
				t.Fatal(err)
			}
			binaryDecoded := &chillv4.SearchResponse{}
			if err := proto.Unmarshal(encoded, binaryDecoded); err != nil {
				t.Fatal(err)
			}
			if binaryDecoded.GetCompletion() != test.completion {
				t.Fatalf("binary round trip completion = %v, want %v", binaryDecoded.GetCompletion(), test.completion)
			}
			jsonPayload, err := protojson.Marshal(original)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(jsonPayload), `"completion"`); got != test.encoded {
				t.Fatalf("JSON payload %s completion presence = %v, want %v", jsonPayload, got, test.encoded)
			}
			if test.encoded && !strings.Contains(string(jsonPayload), test.completion.String()) {
				t.Fatalf("JSON payload %s does not name %s", jsonPayload, test.completion)
			}
			jsonDecoded := &chillv4.SearchResponse{}
			if err := protojson.Unmarshal(jsonPayload, jsonDecoded); err != nil {
				t.Fatal(err)
			}
			if jsonDecoded.GetCompletion() != test.completion {
				t.Fatalf("JSON round trip completion = %v, want %v", jsonDecoded.GetCompletion(), test.completion)
			}
			if !proto.Equal(original, binaryDecoded) || !proto.Equal(original, jsonDecoded) {
				t.Fatalf("round trip changed response: original=%v binary=%v json=%v", original, binaryDecoded, jsonDecoded)
			}
		})
	}
	var oldJSON chillv4.SearchResponse
	if err := protojson.Unmarshal([]byte(`{"query":"dune"}`), &oldJSON); err != nil {
		t.Fatal(err)
	}
	if oldJSON.GetCompletion() != chillv4.SearchCompletion_SEARCH_COMPLETION_UNSPECIFIED {
		t.Fatalf("old JSON response completion = %v, want SEARCH_COMPLETION_UNSPECIFIED", oldJSON.GetCompletion())
	}
	var oldBinary chillv4.SearchResponse
	if err := proto.Unmarshal([]byte{0x0a, 0x04, 'd', 'u', 'n', 'e'}, &oldBinary); err != nil {
		t.Fatal(err)
	}
	if oldBinary.GetCompletion() != chillv4.SearchCompletion_SEARCH_COMPLETION_UNSPECIFIED {
		t.Fatalf("old binary response completion = %v, want SEARCH_COMPLETION_UNSPECIFIED", oldBinary.GetCompletion())
	}
}

func TestBingeCatalogOriginKeepsMediaTypeOnTheWire(t *testing.T) {
	for _, mediaType := range []chillv4.BingeMediaType{
		chillv4.BingeMediaType_BINGE_MEDIA_TYPE_UNSPECIFIED,
		chillv4.BingeMediaType_BINGE_MEDIA_TYPE_MOVIE,
		chillv4.BingeMediaType_BINGE_MEDIA_TYPE_TV_SHOW,
	} {
		payload := `{"url":"magnet:?xt=urn:btih:example","catalogOrigin":{"bingeMediaType":"` + mediaType.String() + `"}}`
		var fromJSON chillv4.AddTransferRequest
		if err := protojson.Unmarshal([]byte(payload), &fromJSON); err != nil {
			t.Fatal(err)
		}
		encoded, err := proto.Marshal(&fromJSON)
		if err != nil {
			t.Fatal(err)
		}
		var decoded chillv4.AddTransferRequest
		if err := proto.Unmarshal(encoded, &decoded); err != nil {
			t.Fatal(err)
		}
		origin, ok := decoded.GetCatalogOrigin().GetCatalog().(*chillv4.CatalogOrigin_BingeMediaType)
		if !ok || origin.BingeMediaType != mediaType {
			t.Fatalf("binge origin lost: want %v, got %v", mediaType, decoded.GetCatalogOrigin())
		}
	}
}

func TestPlaybackContractsPreserveIDsAndStates(t *testing.T) {
	request := &chillv4.ResolvePlaybackRequest{FileId: math.MaxInt64}
	encoded, err := protojson.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var decoded chillv4.ResolvePlaybackRequest
	if err := protojson.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.GetFileId() != math.MaxInt64 {
		t.Fatal("file ID lost precision")
	}
	for _, payload := range []string{
		`{"ready":{"media":{"url":"https://example.com/movie.mp4","expiryUnknown":true}}}`,
		`{"ready":{"media":{"url":"https://example.com/movie.mp4","expiresAt":"2030-01-01T00:00:00Z"}}}`,
		`{"pending":{"reason":"PENDING_REASON_PROCESSING"}}`,
		`{"unavailable":{"reason":"UNAVAILABLE_REASON_NOT_FOUND"}}`,
	} {
		var response chillv4.ResolvePlaybackResponse
		if err := protojson.Unmarshal([]byte(payload), &response); err != nil {
			t.Fatal(err)
		}
		if response.GetResult() == nil {
			t.Fatal("missing playback result")
		}
		if ready := response.GetReady(); ready != nil && ready.GetMedia().GetExpiry() == nil {
			t.Fatal("missing media expiry state")
		}
	}
}

type unresolvedBingeTitles struct {
	chillv4connect.UnimplementedUserServiceHandler
}

func (unresolvedBingeTitles) CreateBinge(context.Context, *chillv4.CreateBingeRequest) (*chillv4.CreateBingeResponse, error) {
	detail, err := connectproto.NewErrorDetail(&chillv4.BingeItemsUnresolved{ImdbIds: []string{"tt0000001", "tt0000002"}})
	if err != nil {
		return nil, err
	}
	return nil, connect.NewError(connect.CodeInvalidArgument, "binge items could not be resolved").WithDetail(detail)
}

func TestUnresolvedBingeTitlesReachClientAsErrorDetail(t *testing.T) {
	server := connect.NewServer()
	chillv4connect.RegisterUserServiceHandler(server, unresolvedBingeTitles{})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	httpServer := httptest.NewServer(mux)
	t.Cleanup(httpServer.Close)
	client := chillv4connect.NewUserServiceClient(connect.NewClient(connecthttp.NewTransport(httpServer.Client(), httpServer.URL)))

	_, err := client.CreateBinge(t.Context(), &chillv4.CreateBingeRequest{Title: "Heists"})

	var connectErr *connect.Error
	if !errors.As(err, &connectErr) || connectErr.Code() != connect.CodeInvalidArgument {
		t.Fatalf("expected invalid_argument, got %v", err)
	}
	var unresolved []string
	for _, detail := range connectErr.Details() {
		message, err := connectproto.UnmarshalErrorDetail(detail)
		if err != nil {
			t.Fatal(err)
		}
		if items, ok := message.(*chillv4.BingeItemsUnresolved); ok {
			unresolved = items.GetImdbIds()
		}
	}
	if !slices.Equal(unresolved, []string{"tt0000001", "tt0000002"}) {
		t.Fatalf("unresolved IMDb IDs = %v", unresolved)
	}
}
