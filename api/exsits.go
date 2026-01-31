package api

import (
	"api/model"
	"net/http"
)

// check identifier is exsits

func ExsitsIdentifier(w http.ResponseWriter, r *http.Request) {
	identifier := r.FormValue("identifier")
	exsit, _ := model.ExsitsIdentifier(identifier)
	if exsit {
		w.Write([]byte(`{"code": 0}`))
	} else {
		w.Write([]byte(`{"code": 1}`))
	}

}
