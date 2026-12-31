DROP TRIGGER IF EXISTS trg_audit_logs_immutable ON audit_logs;
DROP FUNCTION IF EXISTS prevent_audit_log_mutation();

DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS check_ins;
DROP TABLE IF EXISTS documents;
DROP TABLE IF EXISTS vault_signers;
DROP TABLE IF EXISTS vaults;
DROP TABLE IF EXISTS asset_inventory;
DROP TABLE IF EXISTS case_invitations;
DROP TABLE IF EXISTS trust_cases;
DROP TABLE IF EXISTS firm_memberships;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS firms;
