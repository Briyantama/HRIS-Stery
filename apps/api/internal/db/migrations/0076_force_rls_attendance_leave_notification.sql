-- +goose Up
-- These tables enabled RLS but never forced it, so their owner skipped the policies. Auth, employee,
-- audit and document already force it.
ALTER TABLE attendance.attendance_records FORCE ROW LEVEL SECURITY;
ALTER TABLE leave.leave_types FORCE ROW LEVEL SECURITY;
ALTER TABLE leave.leave_requests FORCE ROW LEVEL SECURITY;
ALTER TABLE leave.leave_balances FORCE ROW LEVEL SECURITY;
ALTER TABLE notification.notifications FORCE ROW LEVEL SECURITY;
ALTER TABLE notification.notification_channel_configs FORCE ROW LEVEL SECURITY;

-- +goose Down
ALTER TABLE notification.notification_channel_configs NO FORCE ROW LEVEL SECURITY;
ALTER TABLE notification.notifications NO FORCE ROW LEVEL SECURITY;
ALTER TABLE leave.leave_balances NO FORCE ROW LEVEL SECURITY;
ALTER TABLE leave.leave_requests NO FORCE ROW LEVEL SECURITY;
ALTER TABLE leave.leave_types NO FORCE ROW LEVEL SECURITY;
ALTER TABLE attendance.attendance_records NO FORCE ROW LEVEL SECURITY;
