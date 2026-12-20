package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandler "app/handlers/auth"
	"app/handlers/categories"
	"app/handlers/chat"
	"app/handlers/dashboard"
	"app/handlers/entities"
	"app/handlers/printer"
	"app/handlers/profiles"
	"app/handlers/scanpages"
	"app/handlers/scans"
	"app/handlers/search"
	"app/handlers/tags"
	"app/handlers/versions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandler.Create).Name("login")
		route.Post("/login", authhandler.Store).Name("login.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandler.Destroy).Name("logout")

		route.Get("/", dashboard.Index).Name("dashboard")
		route.Get("/search", search.Index).Name("search.index")

		route.Get("/chat", chat.Index).Name("chat.index")
		route.Post("/chat/messages", chat.Store).Name("chat.store")
		route.Delete("/chat/messages", chat.Destroy).Name("chat.destroy")
		route.Patch("/chat/settings", chat.UpdateSettings).Name("chat.settings")
		route.Post("/chat/test", chat.TestConnection).Name("chat.test")
		route.Post("/chat/reindex", chat.Reindex).Name("chat.reindex")

		route.Get("/printer", printer.Edit).Name("printer.edit")
		route.Patch("/printer", printer.Update).Name("printer.update")
		route.Get("/printer/status", printer.Show).Name("printer.status")
		route.Post("/printer/test", printer.Test).Name("printer.test")

		route.Post("/scans", scans.Store).Name("scans.store")
		route.Get("/scans/{scan}", scans.Show).Name("scans.show")
		route.Patch("/scans/{scan}", scans.Update).Name("scans.update")
		route.Delete("/scans/{scan}", scans.Destroy).Name("scans.destroy")
		route.Get("/scans/{scan}/document", scans.Document).Name("scans.document")
		route.Post("/scans/{scan}/pages", scanpages.Store).Name("scans.pages.store")
		route.Get("/scans/{scan}/pages/{scan_page}", scanpages.Show).Name("scans.pages.show")
		route.Delete("/scans/{scan}/pages/{scan_page}", scanpages.Destroy).Name("scans.pages.destroy")

		route.Post("/profiles", profiles.Store).Name("profiles.store")
		route.Get("/profiles/{profile}", profiles.Show).Name("profiles.show")
		route.Patch("/profiles/{profile}", profiles.Update).Name("profiles.update")
		route.Delete("/profiles/{profile}", profiles.Destroy).Name("profiles.destroy")

		route.Get("/categories", categories.Index).Name("categories.index")
		route.Post("/categories", categories.Store).Name("categories.store")
		route.Patch("/categories/{category}", categories.Update).Name("categories.update")
		route.Delete("/categories/{category}", categories.Destroy).Name("categories.destroy")

		route.Get("/tags", tags.Index).Name("tags.index")
		route.Get("/tags/{tag}", tags.Show).Name("tags.show")
		route.Post("/tags", tags.Store).Name("tags.store")
		route.Patch("/tags/{tag}", tags.Update).Name("tags.update")
		route.Delete("/tags/{tag}", tags.Destroy).Name("tags.destroy")

		route.Post("/documents", entities.Store).Name("documents.store").Limits(web.Limits{Uploads: 100 << 20})
		route.Get("/documents/{document_entity}", entities.Show).Name("documents.show")
		route.Patch("/documents/{document_entity}", entities.Update).Name("documents.update")
		route.Delete("/documents/{document_entity}", entities.Destroy).Name("documents.destroy")

		route.Post("/documents/{document_entity}/versions", versions.Store).Name("versions.store").Limits(web.Limits{Uploads: 100 << 20})
		route.Patch("/versions/{document_version}", versions.Update).Name("versions.update")
		route.Delete("/versions/{document_version}", versions.Destroy).Name("versions.destroy")
		route.Get("/versions/{document_version}/preview", versions.Show).Name("versions.preview")
		route.Get("/versions/{document_version}/download", versions.Download).Name("versions.download")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
