import { create } from "@bufbuild/protobuf";
import {
  ResolvePlaybackRequestSchema,
  type ResolvePlaybackRequest,
  SearchSettingsSchema,
  type SearchSettings,
  UserService,
} from "@chill-institute/contracts/chill/v4/api_pb";

const request: ResolvePlaybackRequest = create(ResolvePlaybackRequestSchema, {
  fileId: 9223372036854775807n,
});
const fileId: bigint = request.fileId;
const input: typeof ResolvePlaybackRequestSchema = UserService.method.resolvePlayback.input;

const betaPreference: SearchSettings = create(SearchSettingsSchema, {
  searchRedesignBeta: true,
});
const betaValue: boolean | undefined = betaPreference.searchRedesignBeta;
