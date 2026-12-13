import { create } from "@bufbuild/protobuf";
import {
  ResolvePlaybackRequestSchema,
  type ResolvePlaybackRequest,
  UserService,
} from "@chill-institute/contracts/chill/v4/api_pb";

const request: ResolvePlaybackRequest = create(ResolvePlaybackRequestSchema, {
  fileId: 9223372036854775807n,
});
const fileId: bigint = request.fileId;
const input: typeof ResolvePlaybackRequestSchema = UserService.method.resolvePlayback.input;
