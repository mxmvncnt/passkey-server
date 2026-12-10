-- name: CreateCredential :exec
INSERT INTO webauthn_credentials (credential_id, user_id, nickname, public_key, attestation_type, aaguid, sign_count, transports, user_present_flag, user_verified_flag, backup_eligible_flag, backup_state_flag, clone_warning)
VALUES (@credential_id::bytea, @user_id::uuid, @nickname::text, @public_key::bytea, @attestation_type::text, @aaguid::uuid, @sign_count::bigint, @transports::text[], @user_present_flag::boolean, @user_verified_flag::boolean, @backup_eligible_flag::boolean, @backup_state_flag::boolean, @clone_warning::boolean);

-- name: ListCredentialsForUser :many
SELECT *
FROM webauthn_credentials
WHERE user_id = @user_id::uuid;

-- name: DeleteCredential :exec
DELETE FROM webauthn_credentials
WHERE user_id = @user_id::uuid AND id = @id::uuid;

-- name: IsUserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE webauthn_name = @webauthn_name::text);

-- name: CreateUser :exec
INSERT INTO users (id) VALUES (@id::uuid);

-- name: UpdateSignCountForCredential :exec
UPDATE webauthn_credentials
SET sign_count = @sign_count::bigint, last_used_at = NOW()
WHERE credential_id = @credential_id::bytea;

-- name: GetUserFromID :one
SELECT * FROM users WHERE id = @id::uuid;