package site

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/codinomello/weebie/internal/web"
	"github.com/codinomello/weebie/internal/web/pages/public"
)

func Register(mux *http.ServeMux) {
	pages := map[string]func() templ.Component{
		"GET /{$}":     public.Main,
		"GET /about":   public.About,
		"GET /explore": public.Explore,
		"GET /project": public.Project,
		"GET /ods":     public.Ods,
		"GET /signin":  public.SignIn,
		"GET /signup":  public.SignUp,
		"GET /signout": public.SignOut,
	}
	for path, page := range pages {
		mux.HandleFunc(path, render(page))
	}
	mux.Handle("/images/", http.StripPrefix("/images/", http.FileServer(http.FS(web.Images()))))
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(web.Static()))))
	mux.Handle("/scripts/", http.StripPrefix("/scripts/", http.FileServer(http.FS(web.Scripts()))))
}

func render(page func() templ.Component) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := page().Render(r.Context(), w); err != nil {
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
		}
	}
}
