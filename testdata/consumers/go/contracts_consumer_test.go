package consumer_test

import (
	"context"
	"errors"
	"io"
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

func searchStreamRoundTrip(t *testing.T, original *chillv4.SearchStreamEvent) {
	t.Helper()
	encoded, err := proto.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	binaryDecoded := &chillv4.SearchStreamEvent{}
	if err := proto.Unmarshal(encoded, binaryDecoded); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(original, binaryDecoded) {
		t.Fatalf("binary round trip changed event: original=%v decoded=%v", original, binaryDecoded)
	}
	jsonPayload, err := protojson.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	jsonDecoded := &chillv4.SearchStreamEvent{}
	if err := protojson.Unmarshal(jsonPayload, jsonDecoded); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(original, jsonDecoded) {
		t.Fatalf("JSON round trip changed event: original=%v payload=%s decoded=%v", original, jsonPayload, jsonDecoded)
	}
}

func TestSearchStreamSequenceRetryAndRoundTrip(t *testing.T) {
	if chillv4.SearchQueryProfile_SEARCH_QUERY_PROFILE_UNSPECIFIED != 0 ||
		chillv4.SearchQueryProfile_SEARCH_QUERY_PROFILE_RAW != 1 ||
		chillv4.SearchQueryProfile_SEARCH_QUERY_PROFILE_SMART != 2 {
		t.Fatal("search query profile enum numbers changed")
	}
	if chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_UNSPECIFIED != 0 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_PENDING != 1 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_STARTED != 2 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_SUCCEEDED != 3 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_EMPTY != 4 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_LATE != 5 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_FAILED != 6 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_CANCELED != 7 ||
		chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_SKIPPED != 8 {
		t.Fatal("search tracker event status enum numbers changed")
	}

	events := []*chillv4.SearchStreamEvent{
		{
			Sequence: 1,
			Event: &chillv4.SearchStreamEvent_Started{Started: &chillv4.SearchStreamStarted{
				Query:        "dune",
				TrackerIds:   []string{"alpha", "beta"},
				QueryProfile: chillv4.SearchQueryProfile_SEARCH_QUERY_PROFILE_SMART,
			}},
		},
		{
			Sequence: 2,
			Event: &chillv4.SearchStreamEvent_Tracker{Tracker: &chillv4.SearchStreamTracker{
				Attempt:            0,
				ProviderQueryIndex: 0,
				TrackerId:          "alpha",
				Status:             chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_FAILED,
				ErrorMessage:       "tracker unavailable",
				ElapsedMs:          proto.Int32(120),
			}},
		},
		{
			Sequence: 3,
			Event: &chillv4.SearchStreamEvent_Tracker{Tracker: &chillv4.SearchStreamTracker{
				Attempt:            1,
				ProviderQueryIndex: 0,
				TrackerId:          "alpha",
				Status:             chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_SUCCEEDED,
				Results: []*chillv4.SearchResult{{
					Id:      "release-1",
					Title:   "Dune 2021 1080p",
					Indexer: "alpha",
					Link:    "https://alpha.example/1",
				}},
				Stat:      &chillv4.IndexerStat{Id: "alpha", Name: "Alpha", ElapsedMs: 40, ResultCount: 1},
				ElapsedMs: proto.Int32(40),
			}},
		},
		{
			Sequence: 4,
			Event: &chillv4.SearchStreamEvent_PreviewReady{PreviewReady: &chillv4.SearchStreamPreviewReady{
				SelectedTrackers: 2,
				NonemptyTrackers: 1,
				Quorum:           1,
			}},
		},
		{
			Sequence: 5,
			Event: &chillv4.SearchStreamEvent_Tracker{Tracker: &chillv4.SearchStreamTracker{
				Attempt:            0,
				ProviderQueryIndex: 1,
				TrackerId:          "beta",
				Status:             chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_SUCCEEDED,
				Results: []*chillv4.SearchResult{
					{Id: "release-1", Title: "Dune 2021 1080p", Indexer: "beta", Link: "https://beta.example/1"},
					{Id: "release-2", Title: "Dune 2021 2160p", Indexer: "beta", Link: "https://beta.example/2"},
				},
				ElapsedMs: proto.Int32(75),
			}},
		},
		{
			Sequence: 6,
			Event: &chillv4.SearchStreamEvent_Done{Done: &chillv4.SearchStreamDone{
				Completion:   chillv4.SearchCompletion_SEARCH_COMPLETION_FINAL,
				TotalResults: 3,
				IndexerStats: []*chillv4.IndexerStat{
					{Id: "alpha", Name: "Alpha", ElapsedMs: 160, ResultCount: 1},
					{Id: "beta", Name: "Beta", ElapsedMs: 75, ResultCount: 2},
				},
			}},
		},
	}

	var previousSequence uint64
	kinds := make([]string, 0, len(events))
	for _, event := range events {
		if event.GetSequence() != previousSequence+1 || event.GetSequence() == 0 {
			t.Fatalf("sequence = %d, want %d", event.GetSequence(), previousSequence+1)
		}
		previousSequence = event.GetSequence()
		switch event.GetEvent().(type) {
		case *chillv4.SearchStreamEvent_Started:
			kinds = append(kinds, "started")
		case *chillv4.SearchStreamEvent_Tracker:
			kinds = append(kinds, "tracker")
		case *chillv4.SearchStreamEvent_PreviewReady:
			kinds = append(kinds, "preview_ready")
		case *chillv4.SearchStreamEvent_Done:
			kinds = append(kinds, "done")
		default:
			t.Fatalf("unexpected event kind at sequence %d", event.GetSequence())
		}
		searchStreamRoundTrip(t, event)
	}
	if !slices.Equal(kinds, []string{"started", "tracker", "tracker", "preview_ready", "tracker", "done"}) {
		t.Fatalf("event order = %v", kinds)
	}

	retryEvent := events[2].GetTracker()
	if retryEvent.GetAttempt() != 1 || retryEvent.GetProviderQueryIndex() != 0 {
		t.Fatalf("retry event attempt=%d provider_query_index=%d", retryEvent.GetAttempt(), retryEvent.GetProviderQueryIndex())
	}
	initialEvent := events[1].GetTracker()
	if initialEvent.GetAttempt() != 0 {
		t.Fatalf("initial event attempt = %d, want 0", initialEvent.GetAttempt())
	}
	betaEvent := events[4].GetTracker()
	if betaEvent.GetProviderQueryIndex() != 1 {
		t.Fatalf("beta provider_query_index = %d, want 1", betaEvent.GetProviderQueryIndex())
	}
	if events[5].GetDone().GetTotalResults() != 3 {
		t.Fatalf("done total_results = %d, want 3", events[5].GetDone().GetTotalResults())
	}
	if events[3].GetPreviewReady().GetQuorum() != 1 {
		t.Fatalf("preview quorum = %d, want 1", events[3].GetPreviewReady().GetQuorum())
	}
	startedJSON, err := protojson.Marshal(events[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(startedJSON), "SEARCH_QUERY_PROFILE_SMART") {
		t.Fatalf("started JSON missing query profile: %s", startedJSON)
	}
	trackerJSON, err := protojson.Marshal(events[4])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(trackerJSON), `"providerQueryIndex":1`) {
		t.Fatalf("tracker JSON missing provider query index: %s", trackerJSON)
	}
	for _, field := range []string{"providerQuery", "rewrittenQuery", "queryText"} {
		if strings.Contains(string(trackerJSON), `"`+field+`"`) {
			t.Fatalf("tracker JSON exposes provider query field %q: %s", field, trackerJSON)
		}
	}

	doneJSON, err := protojson.Marshal(events[5])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(doneJSON), `"failure"`) {
		t.Fatalf("done JSON must not carry stream failure: %s", doneJSON)
	}

	var request chillv4.UserSearchStreamRequest
	if err := protojson.Unmarshal([]byte(`{"query":"dune","indexerId":"alpha"}`), &request); err != nil {
		t.Fatal(err)
	}
	if request.GetQuery() != "dune" || request.GetIndexerId() != "alpha" {
		t.Fatalf("stream request = %v", &request)
	}
	var rejected chillv4.UserSearchStreamRequest
	if err := protojson.Unmarshal([]byte(`{"query":"dune","wait":"SEARCH_WAIT_FASTEST"}`), &rejected); err == nil {
		t.Fatal("stream request JSON must reject wait field")
	}
}

type searchStreamHandler struct {
	chillv4connect.UnimplementedUserServiceHandler
	events []*chillv4.SearchStreamEvent
}

func (h searchStreamHandler) SearchStream(_ context.Context, _ *chillv4.UserSearchStreamRequest, stream chillv4connect.UserServiceSearchStreamServerStream) error {
	for _, event := range h.events {
		if err := stream.Send(event); err != nil {
			return err
		}
	}
	return nil
}

func newSearchStreamClient(t *testing.T, events []*chillv4.SearchStreamEvent) chillv4connect.UserServiceClient {
	t.Helper()
	server := connect.NewServer()
	chillv4connect.RegisterUserServiceHandler(server, searchStreamHandler{events: events})
	mux := http.NewServeMux()
	connecthttp.Mount(mux, server)
	httpServer := httptest.NewServer(mux)
	t.Cleanup(httpServer.Close)
	return chillv4connect.NewUserServiceClient(connect.NewClient(connecthttp.NewTransport(httpServer.Client(), httpServer.URL)))
}

func receiveSearchStreamEvents(t *testing.T, client chillv4connect.UserServiceClient) []*chillv4.SearchStreamEvent {
	t.Helper()
	stream, err := client.SearchStream(t.Context(), &chillv4.UserSearchStreamRequest{Query: "dune"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stream.Close() })
	var events []*chillv4.SearchStreamEvent
	for {
		event, err := stream.Receive()
		if errors.Is(err, io.EOF) {
			return events
		}
		if err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
}

func TestSearchStreamSequencedEventsOverConnect(t *testing.T) {
	events := []*chillv4.SearchStreamEvent{
		{Sequence: 1, Event: &chillv4.SearchStreamEvent_Started{Started: &chillv4.SearchStreamStarted{Query: "dune", TrackerIds: []string{"alpha", "beta"}}}},
		{Sequence: 2, Event: &chillv4.SearchStreamEvent_Tracker{Tracker: &chillv4.SearchStreamTracker{
			Attempt:            0,
			ProviderQueryIndex: 0,
			TrackerId:          "alpha",
			Status:             chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_FAILED,
			ErrorMessage:       "tracker unavailable",
		}}},
		{Sequence: 3, Event: &chillv4.SearchStreamEvent_Tracker{Tracker: &chillv4.SearchStreamTracker{
			Attempt:            1,
			ProviderQueryIndex: 0,
			TrackerId:          "alpha",
			Status:             chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_SUCCEEDED,
			Results:            []*chillv4.SearchResult{{Id: "release-1", Title: "Dune", Indexer: "alpha", Link: "https://alpha.example/1"}},
		}}},
		{Sequence: 4, Event: &chillv4.SearchStreamEvent_PreviewReady{PreviewReady: &chillv4.SearchStreamPreviewReady{SelectedTrackers: 2, NonemptyTrackers: 1, Quorum: 1}}},
		{Sequence: 5, Event: &chillv4.SearchStreamEvent_Done{Done: &chillv4.SearchStreamDone{
			Completion:   chillv4.SearchCompletion_SEARCH_COMPLETION_FINAL,
			TotalResults: 1,
		}}},
	}
	client := newSearchStreamClient(t, events)
	received := receiveSearchStreamEvents(t, client)
	if len(received) != len(events) {
		t.Fatalf("received %d events, want %d", len(received), len(events))
	}
	for i, event := range received {
		if event.GetSequence() != uint64(i+1) {
			t.Fatalf("event %d sequence = %d, want %d", i, event.GetSequence(), i+1)
		}
		if !proto.Equal(event, events[i]) {
			t.Fatalf("event %d changed over stream: got=%v want=%v", i, event, events[i])
		}
	}
	if received[2].GetTracker().GetAttempt() != 1 || received[2].GetTracker().GetProviderQueryIndex() != 0 {
		t.Fatal("retry attempt metadata lost over stream")
	}
}

func TestSearchStreamTerminalErrorKeepsPartialResults(t *testing.T) {
	events := []*chillv4.SearchStreamEvent{
		{Sequence: 1, Event: &chillv4.SearchStreamEvent_Started{Started: &chillv4.SearchStreamStarted{Query: "dune", TrackerIds: []string{"alpha"}}}},
		{Sequence: 2, Event: &chillv4.SearchStreamEvent_Tracker{Tracker: &chillv4.SearchStreamTracker{
			Attempt:            0,
			ProviderQueryIndex: 0,
			TrackerId:          "alpha",
			Status:             chillv4.SearchTrackerEventStatus_SEARCH_TRACKER_EVENT_STATUS_SUCCEEDED,
			Results:            []*chillv4.SearchResult{{Id: "release-1", Title: "Dune", Indexer: "alpha", Link: "https://alpha.example/1"}},
		}}},
		{Sequence: 3, Event: &chillv4.SearchStreamEvent_Error{Error: &chillv4.SearchStreamError{
			Failure:      &chillv4.SearchStreamFailure{Code: "unavailable", Message: "search backend failed", Retryable: true},
			Completion:   chillv4.SearchCompletion_SEARCH_COMPLETION_PARTIAL,
			TotalResults: 1,
			IndexerStats: []*chillv4.IndexerStat{{Id: "alpha", Name: "Alpha", ElapsedMs: 40, ResultCount: 1}},
		}}},
	}
	for _, event := range events {
		searchStreamRoundTrip(t, event)
	}
	client := newSearchStreamClient(t, events)
	received := receiveSearchStreamEvents(t, client)
	if len(received) != 3 {
		t.Fatalf("received %d events, want 3", len(received))
	}
	var results []*chillv4.SearchResult
	startedCount := 0
	for _, event := range received {
		switch payload := event.GetEvent().(type) {
		case *chillv4.SearchStreamEvent_Started:
			startedCount++
		case *chillv4.SearchStreamEvent_Tracker:
			results = append(results, payload.Tracker.GetResults()...)
		}
	}
	if startedCount != 1 {
		t.Fatalf("started events = %d, want 1; the stream must not restart", startedCount)
	}
	terminal := received[len(received)-1].GetError()
	if terminal == nil {
		t.Fatalf("last event is %T, want terminal error", received[len(received)-1].GetEvent())
	}
	if terminal.GetCompletion() != chillv4.SearchCompletion_SEARCH_COMPLETION_PARTIAL ||
		terminal.GetTotalResults() != 1 ||
		terminal.GetFailure().GetCode() != "unavailable" ||
		!terminal.GetFailure().GetRetryable() {
		t.Fatalf("terminal error = %v", terminal)
	}
	if stats := terminal.GetIndexerStats(); len(stats) != 1 || stats[0].GetId() != "alpha" || stats[0].GetResultCount() != 1 {
		t.Fatalf("partial stats lost after terminal error: %v", terminal.GetIndexerStats())
	}
	if len(results) != 1 || results[0].GetId() != "release-1" || results[0].GetLink() != "https://alpha.example/1" {
		t.Fatalf("partial results lost after terminal error: %v", results)
	}
	for i, event := range received {
		if event.GetSequence() != uint64(i+1) {
			t.Fatalf("event %d sequence = %d, want %d", i, event.GetSequence(), i+1)
		}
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
