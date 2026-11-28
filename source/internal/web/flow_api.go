package web

import (
	"context"
	"net/http"
	"time"

	"flowdir/internal/core"
	"flowdir/internal/flow"
)

func (w *WebServer) flowGate(rw http.ResponseWriter, s *Session) bool {
	if flow.FlowSvc == nil {
		core.JsonError(rw, http.StatusServiceUnavailable, "this node has no flow collector")
		return false
	}
	return true
}

func (w *WebServer) handleFlowReport(rw http.ResponseWriter, r *http.Request, s *Session) {
	if !w.flowGate(rw, s) {
		return
	}
	series := r.URL.Query().Get("series") == "1"
	q, err := flow.FlowSvc.ParseFlowQuery(r.URL.Query(), series)
	if err != nil {
		core.JsonError(rw, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), flow.FlowReportTimeout(q))
	defer cancel()
	rep := flow.FlowSvc.BuildReply(ctx, q)
	core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "data": rep})
}

func (w *WebServer) handleFlowExporters(rw http.ResponseWriter, r *http.Request, s *Session) {
	if !w.flowGate(rw, s) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	ex, errs := flow.FlowSvc.AllExporters(ctx)
	if ex == nil {
		ex = []flow.FlowExporterInfo{}
	}
	core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "data": map[string]any{"exporters": ex, "node_errors": errs}})
}

func (w *WebServer) handleFlowStatus(rw http.ResponseWriter, r *http.Request, s *Session) {
	if !w.flowGate(rw, s) {
		return
	}
	if r.URL.Query().Get("local") == "1" { // this node only (the Settings page reads the folder in use)
		core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "data": map[string]any{"nodes": []flow.FlowNodeStatus{flow.FlowSvc.Status()}}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	st, errs := flow.FlowSvc.AllStatus(ctx)
	core.WriteJSON(rw, http.StatusOK, map[string]any{"ok": true, "data": map[string]any{"nodes": st, "node_errors": errs}})
}
