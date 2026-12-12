package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"flowdir/internal/core"
	"flowdir/internal/flow"
)

// PUT /api/flow/saved {"save": {…}} adds a saved search of the Flow page or replaces the one of that name (case ignored; "rename"
// names the one it replaces when the name changes), {"delete": "name"} removes one.  It answers with the list as saved.  A filter
// the reports would refuse is refused here.  Read-only users cannot (as every write).
func (w *WebServer) handleFlowSaved(rw http.ResponseWriter, r *http.Request, s *Session) {
	var req struct {
		Save   *core.FlowSavedCfg `json:"save"`
		Rename string             `json:"rename"`
		Delete string             `json:"delete"`
	}
	if !core.ReadJSON(rw, r, 64<<10, &req) {
		return
	}
	if (req.Save == nil) == (req.Delete == "") {
		core.JsonError(rw, http.StatusBadRequest, "say what to do: save or delete")
		return
	}
	if req.Save != nil {
		a := req.Save
		a.Name = strings.TrimSpace(a.Name)
		a.Filter = strings.TrimSpace(a.Filter)
		a.Who, a.At = s.User, time.Now().Unix()
		if err := a.Validate(); err != nil {
			core.JsonError(rw, http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), "flow: "))
			return
		}
		if flow.FlowSvc != nil { // the filter and the grouping as a report reads them (the range is checked above)
			v := url.Values{"range": {"1h"}, "filter": {a.Filter}, "by": {a.By}, "metric": {a.Metric}}
			if _, err := flow.FlowSvc.ParseFlowQuery(v, true); err != nil {
				core.JsonError(rw, http.StatusUnprocessableEntity, err.Error())
				return
			}
		}
	}
	var list []core.FlowSavedCfg
	ok := w.changeFlow(rw, r, s, func(fc *core.FlowConfig) (note string, err error) {
		list, note, err = core.ChangeFlowSaved(fc.Saved, req.Save, req.Rename, req.Delete)
		fc.Saved = list
		return note, err
	})
	if !ok {
		return
	}
	if list == nil {
		list = []core.FlowSavedCfg{}
	}
	core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "saved": list})
}

// changeFlow reads settings.flow, changes it and saves it, again when somebody else saved in between.  A change with no note is no
// change and is not saved.  false: the error has been answered.
func (w *WebServer) changeFlow(rw http.ResponseWriter, r *http.Request, s *Session, change func(*core.FlowConfig) (string, error)) bool {
	for try := 0; ; try++ {
		cur, _, err := w.Mg.LiveConfig()
		if err != nil {
			core.JsonError(rw, http.StatusInternalServerError, err.Error())
			return false
		}
		base := core.ConfigBase(cur)
		b, err := json.Marshal(cur)
		if err != nil {
			core.JsonError(rw, http.StatusInternalServerError, err.Error())
			return false
		}
		dc := core.NewDaemonConfig()
		if err := json.Unmarshal(b, dc); err != nil {
			core.JsonError(rw, http.StatusInternalServerError, err.Error())
			return false
		}
		if dc.Settings.Flow == nil {
			dc.Settings.Flow = &core.FlowConfig{}
		}
		note, err := change(dc.Settings.Flow)
		if err != nil {
			core.JsonError(rw, http.StatusUnprocessableEntity, strings.TrimPrefix(err.Error(), "flow: "))
			return false
		}
		if note == "" {
			return true
		}
		if err := dc.Validate(); err != nil {
			core.JsonError(rw, http.StatusUnprocessableEntity, err.Error())
			return false
		}
		err = w.Mg.PutConfigBase(dc, s.User, note, base)
		if errors.Is(err, core.ErrConfigChanged) && try < 3 {
			continue
		}
		if err != nil {
			core.JsonError(rw, http.StatusInternalServerError, err.Error())
			return false
		}
		core.Infof("web: %q: %s (from %s)", s.User, note, core.ClientIP(r))
		return true
	}
}

// GET /api/flow/saved: the Flow page's saved searches (read-only users too).
func (w *WebServer) handleFlowSavedList(rw http.ResponseWriter, r *http.Request, s *Session) {
	list := []core.FlowSavedCfg{}
	if cur, _, err := w.Mg.LiveConfig(); err == nil && cur.Settings.Flow != nil && cur.Settings.Flow.Saved != nil {
		list = cur.Settings.Flow.Saved
	}
	core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "saved": list})
}
