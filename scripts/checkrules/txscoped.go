package main

// txScopedDBMethods lists the usecase methods that must resolve the DB via
// ctxtx.DB(ctx, u.DB) so their writes join the de-dup transaction. A bare u.DB
// there silently runs outside that transaction and reintroduces the loss the
// transactional wrapper removed.
//
// The reason this file is project-owned is because the list names domain code:
// syncrules skips it, so a sync keeps this project's methods instead of the
// template's demo entries.
var txScopedDBMethods = map[string][]string{
	"internal/usecase/notificationusecase/notification_usecase_impl.go": {"Record"},
}
