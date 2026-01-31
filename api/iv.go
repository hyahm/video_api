package api

import (
	"api/resp"
	"net/http"
	"os"
	"path/filepath"

	"github.com/hyahm/golog"
	"github.com/hyahm/xmux"
)

func GetIV(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(filepath.Join("iv", xmux.Var(r)["filename"]))
	if err != nil {
		golog.Error(err)
		w.Write(resp.ErrorE(err))
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write(b)
}
