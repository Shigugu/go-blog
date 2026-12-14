package main

import (
	"html/template"
	"log"
	"net/http"
)

type WelcomePageData struct {
	PageTitle string
	UserName  string
	Posts     []*Post
}

func logging(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.URL.Path)
		f(w, r)
	}
}

func handleFunc(pattern string, f http.HandlerFunc) {
	http.HandleFunc(pattern, logging(f))
}

func notFound(w http.ResponseWriter) {
	http.Error(w, "Post not found", http.StatusNotFound)
}

func main() {
	index, err := buildPostIndex()
	if err != nil {
		log.Fatalf("could not index posts: %v", err)
	}

	fs := http.FileServer(http.Dir("assets/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	handleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		data := WelcomePageData{
			PageTitle: "Mon blog",
			UserName:  "Gilgamesh",
			Posts:     index.Posts,
		}
		tmpl := template.Must(template.ParseFiles("index.html"))
		if err := tmpl.Execute(w, data); err != nil {
			log.Println(err)
		}
	})

	handleFunc("GET /posts/{slug}", func(w http.ResponseWriter, req *http.Request) {
		filename, ok := index.bySlug[req.PathValue("slug")]
		if !ok {
			notFound(w)

			return
		}
		post, err := loadPost(filename)
		if err != nil {
			log.Println(err)
			notFound(w)

			return
		}
		postTmpl := template.Must(template.ParseFiles("post.html"))
		if err := postTmpl.Execute(w, post); err != nil {
			log.Println(err)
		}
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
