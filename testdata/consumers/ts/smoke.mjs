import assert from "node:assert/strict";
import { create, fromBinary, fromJson, toBinary, toJson } from "@bufbuild/protobuf";
import {
  ResolvePlaybackRequestSchema,
  ResolvePlaybackResponseSchema,
  AddTransferRequestSchema,
  CatalogOriginSchema,
  CatalogSettingsSchema,
  CatalogSort,
  CoreSearchRequestSchema,
  DownloadSettingsSchema,
  ReleaseInfoSchema,
  SearchCompletion,
  SearchQueryProfile,
  SearchResponseSchema,
  SearchSettingsSchema,
  SearchResultSchema,
  SearchResultDisplayBehavior,
  SearchStreamDoneSchema,
  SearchStreamErrorSchema,
  SearchStreamEventSchema,
  SearchStreamFailureSchema,
  SearchStreamPreviewReadySchema,
  SearchStreamStartedSchema,
  SearchStreamTrackerSchema,
  SearchTrackerEventStatus,
  SearchWait,
  UserSearchRequestSchema,
  UserSearchStreamRequestSchema,
  UserSettingsSchema,
  UserService,
} from "@chill-institute/contracts/chill/v4/api_pb";

assert.equal(UserService.typeName, "chill.v4.UserService");
assert.equal(SearchResultDisplayBehavior.FASTEST, 2);
for (const [schema, typeName] of [
  [ReleaseInfoSchema, "chill.v4.ReleaseInfo"],
  [SearchResultSchema, "chill.v4.SearchResult"],
  [UserSettingsSchema, "chill.v4.UserSettings"],
  [SearchSettingsSchema, "chill.v4.SearchSettings"],
  [CatalogSettingsSchema, "chill.v4.CatalogSettings"],
  [DownloadSettingsSchema, "chill.v4.DownloadSettings"],
  [CatalogOriginSchema, "chill.v4.CatalogOrigin"],
  [AddTransferRequestSchema, "chill.v4.AddTransferRequest"],
  [CoreSearchRequestSchema, "chill.v4.CoreSearchRequest"],
  [UserSearchRequestSchema, "chill.v4.UserSearchRequest"],
  [SearchResponseSchema, "chill.v4.SearchResponse"],
  [UserSearchStreamRequestSchema, "chill.v4.UserSearchStreamRequest"],
  [SearchStreamEventSchema, "chill.v4.SearchStreamEvent"],
  [SearchStreamStartedSchema, "chill.v4.SearchStreamStarted"],
  [SearchStreamTrackerSchema, "chill.v4.SearchStreamTracker"],
  [SearchStreamPreviewReadySchema, "chill.v4.SearchStreamPreviewReady"],
  [SearchStreamFailureSchema, "chill.v4.SearchStreamFailure"],
  [SearchStreamDoneSchema, "chill.v4.SearchStreamDone"],
  [SearchStreamErrorSchema, "chill.v4.SearchStreamError"],
]) {
  assert.equal(schema.typeName, typeName);
}

assert.equal(UserService.method.searchStream.methodKind, "server_streaming");
assert.equal(UserService.method.searchStream.input, UserSearchStreamRequestSchema);
assert.equal(UserService.method.searchStream.output, SearchStreamEventSchema);
assert.equal(SearchQueryProfile.UNSPECIFIED, 0);
assert.equal(SearchQueryProfile.RAW, 1);
assert.equal(SearchQueryProfile.SMART, 2);
assert.equal(SearchTrackerEventStatus.UNSPECIFIED, 0);
assert.equal(SearchTrackerEventStatus.PENDING, 1);
assert.equal(SearchTrackerEventStatus.STARTED, 2);
assert.equal(SearchTrackerEventStatus.SUCCEEDED, 3);
assert.equal(SearchTrackerEventStatus.EMPTY, 4);
assert.equal(SearchTrackerEventStatus.LATE, 5);
assert.equal(SearchTrackerEventStatus.FAILED, 6);
assert.equal(SearchTrackerEventStatus.CANCELED, 7);
assert.equal(SearchTrackerEventStatus.SKIPPED, 8);

const streamRequestJSON = toJson(
  UserSearchStreamRequestSchema,
  create(UserSearchStreamRequestSchema, { query: "dune", wait: SearchWait.ALL, indexerId: "alpha" }),
);
assert.deepEqual(Object.keys(streamRequestJSON).sort(), ["indexerId", "query"]);
assert.equal(Object.hasOwn(streamRequestJSON, "wait"), false);

function roundTripSearchStreamEvent(event) {
  const json = toJson(SearchStreamEventSchema, event);
  const binaryDecoded = fromBinary(SearchStreamEventSchema, toBinary(SearchStreamEventSchema, event));
  const jsonDecoded = fromJson(SearchStreamEventSchema, json);
  assert.equal(binaryDecoded.sequence, event.sequence);
  assert.equal(binaryDecoded.event.case, event.event.case);
  assert.deepEqual(toJson(SearchStreamEventSchema, binaryDecoded), json);
  assert.deepEqual(toJson(SearchStreamEventSchema, jsonDecoded), json);
  return json;
}

const streamEvents = [
  create(SearchStreamEventSchema, {
    sequence: 1n,
    event: {
      case: "started",
      value: create(SearchStreamStartedSchema, {
        query: "dune",
        trackerIds: ["alpha", "beta"],
        queryProfile: SearchQueryProfile.SMART,
        attempt: 0,
      }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 2n,
    event: {
      case: "tracker",
      value: create(SearchStreamTrackerSchema, {
        attempt: 0,
        providerQueryIndex: 0,
        trackerId: "alpha",
        status: SearchTrackerEventStatus.FAILED,
        errorMessage: "tracker unavailable",
        elapsedMs: 120,
      }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 3n,
    event: {
      case: "tracker",
      value: create(SearchStreamTrackerSchema, {
        attempt: 1,
        providerQueryIndex: 0,
        trackerId: "alpha",
        status: SearchTrackerEventStatus.SUCCEEDED,
        results: [
          create(SearchResultSchema, {
            id: "release-1",
            title: "Dune 2021 1080p",
            indexer: "alpha",
            link: "https://alpha.example/1",
          }),
        ],
        elapsedMs: 40,
      }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 4n,
    event: {
      case: "previewReady",
      value: create(SearchStreamPreviewReadySchema, {
        selectedTrackers: 2,
        nonemptyTrackers: 1,
        quorum: 1,
      }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 5n,
    event: {
      case: "tracker",
      value: create(SearchStreamTrackerSchema, {
        attempt: 0,
        providerQueryIndex: 1,
        trackerId: "beta",
        status: SearchTrackerEventStatus.SUCCEEDED,
        results: [
          create(SearchResultSchema, {
            id: "release-1",
            title: "Dune 2021 1080p",
            indexer: "beta",
            link: "https://beta.example/1",
          }),
          create(SearchResultSchema, {
            id: "release-2",
            title: "Dune 2021 2160p",
            indexer: "beta",
            link: "https://beta.example/2",
          }),
        ],
        elapsedMs: 75,
      }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 6n,
    event: {
      case: "done",
      value: create(SearchStreamDoneSchema, {
        completion: SearchCompletion.FINAL,
        totalResults: 3n,
        indexerStats: [],
      }),
    },
  }),
];

const cases = [];
const resultIdentities = new Set();
for (const [index, event] of streamEvents.entries()) {
  assert.equal(event.sequence, BigInt(index + 1));
  cases.push(event.event.case);
  if (event.event.case === "tracker") {
    for (const result of event.event.value.results) {
      resultIdentities.add(`${result.id}|${result.link}`);
    }
  }
  const json = roundTripSearchStreamEvent(event);
  if (event.event.case === "tracker") {
    assert.equal(
      Object.hasOwn(json.tracker, "providerQuery") || Object.hasOwn(json.tracker, "rewrittenQuery"),
      false,
    );
    if (event.event.value.providerQueryIndex !== 0) {
      assert.equal(json.tracker.providerQueryIndex, event.event.value.providerQueryIndex);
    }
  }
}
assert.deepEqual(cases, ["started", "tracker", "tracker", "previewReady", "tracker", "done"]);
assert.equal(streamEvents[1].event.value.attempt, 0);
assert.equal(streamEvents[2].event.value.attempt, 1);
assert.equal(streamEvents[2].event.value.providerQueryIndex, 0);
assert.equal(streamEvents[4].event.value.providerQueryIndex, 1);
assert.equal(resultIdentities.size, 3);
assert.equal(streamEvents[5].event.value.totalResults, 3n);
assert.equal(streamEvents[5].event.value.completion, SearchCompletion.FINAL);

const doneWithFailure = create(SearchStreamEventSchema, {
  sequence: 3n,
  event: {
    case: "done",
    value: create(SearchStreamDoneSchema, {
      completion: SearchCompletion.PARTIAL,
      totalResults: 1n,
      failure: create(SearchStreamFailureSchema, {
        code: "deadline_exceeded",
        message: "tracker deadline passed",
        retryable: true,
      }),
    }),
  },
});
roundTripSearchStreamEvent(doneWithFailure);
assert.equal(doneWithFailure.event.value.failure.retryable, true);

const failedEvents = [
  create(SearchStreamEventSchema, {
    sequence: 1n,
    event: {
      case: "started",
      value: create(SearchStreamStartedSchema, { query: "dune", trackerIds: ["alpha"] }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 2n,
    event: {
      case: "tracker",
      value: create(SearchStreamTrackerSchema, {
        attempt: 0,
        providerQueryIndex: 0,
        trackerId: "alpha",
        status: SearchTrackerEventStatus.SUCCEEDED,
        results: [
          create(SearchResultSchema, {
            id: "release-1",
            title: "Dune",
            indexer: "alpha",
            link: "https://alpha.example/1",
          }),
        ],
      }),
    },
  }),
  create(SearchStreamEventSchema, {
    sequence: 3n,
    event: {
      case: "error",
      value: create(SearchStreamErrorSchema, {
        failure: create(SearchStreamFailureSchema, {
          code: "unavailable",
          message: "search backend failed",
          retryable: true,
        }),
        completion: SearchCompletion.PARTIAL,
        totalResults: 1n,
      }),
    },
  }),
];
for (const event of failedEvents) {
  roundTripSearchStreamEvent(event);
}
let startedCount = 0;
const partialResults = [];
for (const [index, event] of failedEvents.entries()) {
  assert.equal(event.sequence, BigInt(index + 1));
  if (event.event.case === "started") {
    startedCount += 1;
  }
  if (event.event.case === "tracker") {
    partialResults.push(...event.event.value.results);
  }
}
assert.equal(startedCount, 1);
const terminalError = failedEvents[failedEvents.length - 1].event;
assert.equal(terminalError.case, "error");
assert.equal(terminalError.value.completion, SearchCompletion.PARTIAL);
assert.equal(terminalError.value.totalResults, 1n);
assert.equal(terminalError.value.failure.code, "unavailable");
assert.equal(terminalError.value.failure.retryable, true);
assert.deepEqual(
  partialResults.map((result) => `${result.id}|${result.link}`),
  ["release-1|https://alpha.example/1"],
);

assert.equal(SearchWait.UNSPECIFIED, 0);
assert.equal(SearchWait.ALL, 1);
assert.equal(SearchWait.FASTEST, 2);
assert.equal(SearchCompletion.UNSPECIFIED, 0);
assert.equal(SearchCompletion.FINAL, 1);
assert.equal(SearchCompletion.PARTIAL, 2);

for (const schema of [CoreSearchRequestSchema, UserSearchRequestSchema]) {
  const absent = create(schema, { query: "dune" });
  assert.equal(absent.wait, SearchWait.UNSPECIFIED);
  assert.equal(fromBinary(schema, toBinary(schema, absent)).wait, SearchWait.UNSPECIFIED);
  assert.equal(fromJson(schema, toJson(schema, absent)).wait, SearchWait.UNSPECIFIED);
  assert.equal(Object.hasOwn(toJson(schema, absent), "wait"), false);
  assert.equal(fromJson(schema, { query: "dune" }).wait, SearchWait.UNSPECIFIED);
  for (const wait of [SearchWait.UNSPECIFIED, SearchWait.ALL, SearchWait.FASTEST]) {
    const request = create(schema, { query: "dune", wait });
    assert.equal(request.wait, wait);
    assert.equal(fromBinary(schema, toBinary(schema, request)).wait, wait);
    assert.equal(fromJson(schema, toJson(schema, request)).wait, wait);
  }
  assert.equal(fromJson(schema, { query: "dune", wait: "SEARCH_WAIT_ALL" }).wait, SearchWait.ALL);
  assert.equal(fromJson(schema, { query: "dune", wait: "SEARCH_WAIT_FASTEST" }).wait, SearchWait.FASTEST);
  assert.equal(toJson(schema, create(schema, { query: "dune", wait: SearchWait.FASTEST })).wait, "SEARCH_WAIT_FASTEST");
}

for (const completion of [undefined, SearchCompletion.UNSPECIFIED, SearchCompletion.FINAL, SearchCompletion.PARTIAL]) {
  const response = create(SearchResponseSchema, {
    query: "dune",
    ...(completion === undefined ? {} : { completion }),
  });
  const expected = completion ?? SearchCompletion.UNSPECIFIED;
  assert.equal(response.completion, expected);
  assert.equal(fromBinary(SearchResponseSchema, toBinary(SearchResponseSchema, response)).completion, expected);
  assert.equal(fromJson(SearchResponseSchema, toJson(SearchResponseSchema, response)).completion, expected);
  assert.equal(Object.hasOwn(toJson(SearchResponseSchema, response), "completion"), completion === SearchCompletion.FINAL || completion === SearchCompletion.PARTIAL);
}
assert.equal(fromJson(SearchResponseSchema, { query: "dune" }).completion, SearchCompletion.UNSPECIFIED);
assert.equal(fromJson(SearchResponseSchema, { query: "dune", completion: "SEARCH_COMPLETION_FINAL" }).completion, SearchCompletion.FINAL);
assert.equal(fromJson(SearchResponseSchema, { query: "dune", completion: "SEARCH_COMPLETION_PARTIAL" }).completion, SearchCompletion.PARTIAL);
assert.equal(toJson(SearchResponseSchema, create(SearchResponseSchema, { query: "dune", completion: SearchCompletion.PARTIAL })).completion, "SEARCH_COMPLETION_PARTIAL");

for (const sort of [
  undefined,
  CatalogSort.UNSPECIFIED,
  CatalogSort.POPULARITY,
  CatalogSort.RELEASE_DATE_DESC,
]) {
  const settings = create(CatalogSettingsSchema, { sort });
  for (const decoded of [
    fromBinary(CatalogSettingsSchema, toBinary(CatalogSettingsSchema, settings)),
    fromJson(CatalogSettingsSchema, toJson(CatalogSettingsSchema, settings)),
  ]) {
    assert.equal(decoded.sort, sort);
  }
}

for (const beta of [undefined, true, false]) {
  const settings = create(SearchSettingsSchema, {
    ...(beta === undefined ? {} : { searchRedesign: beta }),
  });
  assert.equal(settings.searchRedesign, beta);
  const binaryRoundTrip = fromBinary(SearchSettingsSchema, toBinary(SearchSettingsSchema, settings));
  assert.equal(binaryRoundTrip.searchRedesign, beta);
  const jsonRoundTrip = fromJson(SearchSettingsSchema, toJson(SearchSettingsSchema, settings));
  assert.equal(jsonRoundTrip.searchRedesign, beta);
  assert.equal(Object.hasOwn(toJson(SearchSettingsSchema, settings), "searchRedesign"), beta !== undefined);
}

const largeId = "9223372036854775807";
const request = fromJson(ResolvePlaybackRequestSchema, { fileId: largeId });
assert.equal(toJson(ResolvePlaybackRequestSchema, request).fileId, largeId);
for (const result of [
  { ready: { media: { url: "https://example.com/movie.mp4", expiryUnknown: true } } },
  { ready: { media: { url: "https://example.com/movie.mp4", expiresAt: "2030-01-01T00:00:00Z" } } },
  { pending: { reason: "PENDING_REASON_PROCESSING" } },
  { unavailable: { reason: "UNAVAILABLE_REASON_NOT_FOUND" } },
]) {
  const parsed = fromJson(ResolvePlaybackResponseSchema, result);
  assert.deepEqual(toJson(ResolvePlaybackResponseSchema, parsed), result);
}
assert.ok(UserService.method.resolvePlayback);

console.log("ts consumer import smoke passed");
