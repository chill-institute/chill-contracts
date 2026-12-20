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
  SearchResponseSchema,
  SearchSettingsSchema,
  SearchResultSchema,
  SearchResultDisplayBehavior,
  SearchWait,
  UserSearchRequestSchema,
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
]) {
  assert.equal(schema.typeName, typeName);
}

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
