import { create } from "@bufbuild/protobuf";
import {
  CoreSearchRequestSchema,
  type CoreSearchRequest,
  ResolvePlaybackRequestSchema,
  type ResolvePlaybackRequest,
  SearchCompletion,
  SearchResponseSchema,
  type SearchResponse,
  SearchSettingsSchema,
  type SearchSettings,
  SearchWait,
  UserSearchRequestSchema,
  type UserSearchRequest,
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
void [coreWait, userWait, completion];
