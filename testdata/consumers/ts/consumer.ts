import { create } from "@bufbuild/protobuf";
import {
  CoreSearchRequestSchema,
  type CoreSearchRequest,
  ResolvePlaybackRequestSchema,
  type ResolvePlaybackRequest,
  SearchCompletion,
  SearchQueryProfile,
  SearchResponseSchema,
  type SearchResponse,
  SearchSettingsSchema,
  type SearchSettings,
  SearchStreamDoneSchema,
  SearchStreamErrorSchema,
  SearchStreamEventSchema,
  type SearchStreamEvent,
  SearchStreamFailureSchema,
  SearchStreamPreviewReadySchema,
  SearchStreamStartedSchema,
  SearchStreamTrackerSchema,
  SearchTrackerEventStatus,
  SearchWait,
  UserSearchRequestSchema,
  type UserSearchRequest,
  UserSearchStreamRequestSchema,
  type UserSearchStreamRequest,
  UserService,
} from "@chill-institute/contracts/chill/v4/api_pb";

const request: ResolvePlaybackRequest = create(ResolvePlaybackRequestSchema, {
  fileId: 9223372036854775807n,
});
const fileId: bigint = request.fileId;
const input: typeof ResolvePlaybackRequestSchema = UserService.method.resolvePlayback.input;

const betaPreference: SearchSettings = create(SearchSettingsSchema, {
  searchRedesign: true,
});
const betaValue: boolean | undefined = betaPreference.searchRedesign;

const coreSearch: CoreSearchRequest = create(CoreSearchRequestSchema, {
  query: "dune",
  wait: SearchWait.FASTEST,
});
const coreWait: SearchWait = coreSearch.wait;
const userSearch: UserSearchRequest = create(UserSearchRequestSchema, {
  query: "dune",
  wait: SearchWait.ALL,
});
const userWait: SearchWait = userSearch.wait;
const searchResponse: SearchResponse = create(SearchResponseSchema, {
  query: "dune",
  completion: SearchCompletion.PARTIAL,
});
const completion: SearchCompletion = searchResponse.completion;

const streamRequest: UserSearchStreamRequest = create(UserSearchStreamRequestSchema, {
  query: "dune",
  indexerId: "alpha",
});
const streamEventSchema: typeof SearchStreamEventSchema = UserService.method.searchStream.output;
const startedEvent: SearchStreamEvent = create(SearchStreamEventSchema, {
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
});
const trackerEvent: SearchStreamEvent = create(SearchStreamEventSchema, {
  sequence: 2n,
  event: {
    case: "tracker",
    value: create(SearchStreamTrackerSchema, {
      attempt: 1,
      providerQueryIndex: 0,
      trackerId: "alpha",
      status: SearchTrackerEventStatus.SUCCEEDED,
      results: [],
      errorMessage: "",
      elapsedMs: 40,
    }),
  },
});
const previewEvent: SearchStreamEvent = create(SearchStreamEventSchema, {
  sequence: 3n,
  event: {
    case: "previewReady",
    value: create(SearchStreamPreviewReadySchema, {
      selectedTrackers: 2,
      nonemptyTrackers: 1,
      quorum: 1,
    }),
  },
});
const doneEvent: SearchStreamEvent = create(SearchStreamEventSchema, {
  sequence: 4n,
  event: {
    case: "done",
    value: create(SearchStreamDoneSchema, {
      completion: SearchCompletion.FINAL,
      totalResults: 1n,
      indexerStats: [],
      failure: undefined,
    }),
  },
});
const errorEvent: SearchStreamEvent = create(SearchStreamEventSchema, {
  sequence: 4n,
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
});
void [coreWait, userWait, completion, streamRequest, streamEventSchema, startedEvent, trackerEvent, previewEvent, doneEvent, errorEvent];
