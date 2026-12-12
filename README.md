# common

protoc -Iproto --go_opt=module=github.com/kifiApp/common --go-grpc_opt=module=github.com/kifiApp/common  --go_out=./gen --go-grpc_out=./gen proto/*.proto

## Internal user directory

`Users.Search` accepts a positive `caller_id`, a trimmed/lowercased query of
3..100 Unicode characters, a limit of 1..20, and unique positive `contact_ids`.
The service validates these bounds. Empty contacts are valid. Omitted
`email_prefix_enabled` defaults to false (exact-email-only); true enables literal
case-insensitive email prefixes. Contact names and whitespace-separated name
words can match prefixes only when the query has no `@`. The caller is excluded;
results are deduplicated and ranked by exact email, contact status, lowercased
display name, then ID before limiting.

`UserSearchResponse.matches` contains `profile` (`id`, `name`, `avatar`),
`username`, and `is_contact`. Username is trusted internal input for gateway
masking, not a public display field.

`Users.BatchGet` accepts a nonempty set of unique positive `ids`, including
owner-enrichment batches exceeding 100 IDs within gRPC message/deadline bounds.
`UserBatchGetResponse.users` contains only `UserPublicProfile`: `id`, `name`,
and `avatar`. Unknown or physically deleted users are omitted; all-missing
requests succeed with empty results. Profiles are returned in ascending ID order.
Invalid requests return `InvalidArgument`; infrastructure failures remain errors.

Both RPCs are internal-only. The gateway authenticates callers, obtains trusted
contacts, authorizes public resolve IDs, masks usernames, and rate-limits access.
Its public resolve limit of 100 IDs is not an internal BatchGet restriction.
Names and avatar metadata come from `user_info.name` and `user_info.avatar_path`;
surviving rows are currently active, with no soft-delete/blocking lifecycle.
Avatar metadata does not authorize remote URL delivery or local file access.