package web

import (
	"net/http"

	"flowdir/internal/core"
	"flowdir/internal/flow"
)

// PUT /api/flow/services {"service": "tcp/8443", "name": "myapp"} names a service; an empty name takes the name away.  It answers
// with the list as saved and the service's built-in name ("" when it has none).  Read-only users cannot (as every write).
func (w *WebServer) handleFlowService(rw http.ResponseWriter, r *http.Request, s *Session) {
	var req struct {
		Service string `json:"service"`
		Name    string `json:"name"`
	}
	if !core.ReadJSON(rw, r, 4<<10, &req) {
		return
	}
	proto, port, _, err := core.ParseFlowService(req.Service)
	if err != nil {
		core.JsonError(rw, http.StatusUnprocessableEntity, "protocol/port, such as tcp/8443")
		return
	}
	var list []core.FlowServiceCfg
	ok := w.changeFlow(rw, r, s, func(fc *core.FlowConfig) (note string, err error) {
		list, note, err = core.ChangeFlowService(fc.Services, req.Service, req.Name)
		fc.Services = list
		return note, err
	})
	if !ok {
		return
	}
	if list == nil {
		list = []core.FlowServiceCfg{}
	}
	core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "services": list, "builtin": flow.BuiltinServiceName(proto, port)})
}
