package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
	"github.com/manufacturing-base/backend-go/internal/model"
	"github.com/manufacturing-base/backend-go/internal/service/linkage"
	"github.com/manufacturing-base/backend-go/internal/service/trace"
	"github.com/manufacturing-base/backend-go/internal/service/workflow"
)

type TraceabilityHandler struct {
	workflow *workflow.Service
	linkage  *linkage.Service
	trace    *trace.Service
}

func NewTraceabilityHandler(wf *workflow.Service, linkSvc *linkage.Service, traceSvc *trace.Service) *TraceabilityHandler {
	return &TraceabilityHandler{workflow: wf, linkage: linkSvc, trace: traceSvc}
}

func (h *TraceabilityHandler) GetGraph(c *gin.Context) {
	idStr := c.Query("correlation_id")
	if idStr == "" {
		response.Error(c, http.StatusBadRequest, 400, "correlation_id 必填")
		return
	}
	corrID := model.NewID(idStr)
	if corrID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效的 correlation_id")
		return
	}
	graph, err := h.workflow.BuildTraceGraph(c.Request.Context(), corrID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	// 始终尝试合并 linkage 数据，为节点补充 stage / route_hint
	linkGraph, linkErr := h.linkage.BuildLinkGraph(c.Request.Context(), corrID)
	if linkErr == nil && len(linkGraph.Links) > 0 {
		if len(graph.Nodes) == 0 {
			graph = traceGraphFromLinks(corrID, linkGraph)
		} else {
			mergeLinkageIntoGraph(graph, corrID, linkGraph)
		}
	}
	response.OK(c, graph)
}

// mergeLinkageIntoGraph 将 linkage 业务单据节点合并到已有的 trace graph 中，
// 为每个 link 创建带 stage / route_hint 的节点，并连接到链路起点。
func mergeLinkageIntoGraph(g *workflow.Graph, corrID model.ID, lg *linkage.LinkGraph) {
	existing := make(map[string]bool, len(g.Nodes))
	for i := range g.Nodes {
		existing[g.Nodes[i].ID] = true
	}
	rootID := corrID.String()
	if !existing[rootID] {
		g.Nodes = append([]workflow.GraphNode{{
			ID:    rootID,
			Label: "链路起点",
			Type:  "correlation",
		}}, g.Nodes...)
		existing[rootID] = true
	}
	prev := rootID
	for _, link := range lg.Links {
		nodeID := link.EntityID
		// 构建更友好的标签：实体类型中文名 + 单据号
		typeName := workflow.EntityTypeLabel(link.EntityType)
		label := link.DocNo
		if typeName != "" && link.DocNo != "" {
			label = typeName + " · " + link.DocNo
		} else if typeName != "" {
			label = typeName
		}
		if !existing[nodeID] {
			g.Nodes = append(g.Nodes, workflow.GraphNode{
				ID:            nodeID,
				Label:         label,
				Type:          link.EntityType,
				AggregateType: link.EntityType,
				AggregateID:   link.EntityID,
				Stage:         link.Stage,
				RouteHint:     link.RouteHint,
				Timestamp:     link.CreatedAt,
			})
			existing[nodeID] = true
		}
		g.Edges = append(g.Edges, workflow.GraphEdge{
			Source: prev,
			Target: nodeID,
			Label:  link.Stage,
		})
		prev = nodeID
	}
}

func traceGraphFromLinks(corrID model.ID, lg *linkage.LinkGraph) *workflow.Graph {
	g := &workflow.Graph{
		CorrelationID: corrID,
		Nodes: []workflow.GraphNode{{
			ID:    corrID.String(),
			Label: "链路起点",
			Type:  "correlation",
		}},
		Edges: []workflow.GraphEdge{},
	}
	prev := corrID.String()
	for _, link := range lg.Links {
		nodeID := link.EntityID
		typeName := workflow.EntityTypeLabel(link.EntityType)
		label := link.DocNo
		if typeName != "" && link.DocNo != "" {
			label = typeName + " · " + link.DocNo
		} else if typeName != "" {
			label = typeName
		}
		g.Nodes = append(g.Nodes, workflow.GraphNode{
			ID:            nodeID,
			Label:         label,
			Type:          link.EntityType,
			AggregateType: link.EntityType,
			AggregateID:   link.EntityID,
			Stage:         link.Stage,
			RouteHint:     link.RouteHint,
			Timestamp:     link.CreatedAt,
		})
		g.Edges = append(g.Edges, workflow.GraphEdge{
			Source: prev,
			Target: nodeID,
			Label:  link.Stage,
		})
		prev = nodeID
	}
	return g
}

// TimelineEvent 追溯时间轴事件（前端友好格式）
type TimelineEvent struct {
	ID            string          `json:"id"`
	EventType     string          `json:"event_type"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	CorrelationID *string         `json:"correlation_id,omitempty"`
	EventData     json.RawMessage `json:"event_data"`
	OccurredAt    string          `json:"occurred_at"`
}

func (h *TraceabilityHandler) GetTimeline(c *gin.Context) {
	idStr := c.Query("correlation_id")
	if idStr == "" {
		response.Error(c, http.StatusBadRequest, 400, "correlation_id 必填")
		return
	}
	corrID := model.NewID(idStr)
	if corrID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效的 correlation_id")
		return
	}
	events, err := h.trace.ByCorrelation(c.Request.Context(), corrID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	out := h.buildMergedTimeline(c.Request.Context(), corrID, events)
	response.OK(c, out)
}

func (h *TraceabilityHandler) buildMergedTimeline(ctx context.Context, corrID model.ID, events []model.TraceabilityEvent) []TimelineEvent {
	out := timelineEventsFromTrace(events)

	covered := make(map[string]bool, len(events))
	for _, ev := range events {
		covered[ev.AggregateID] = true
	}

	linkGraph, linkErr := h.linkage.BuildLinkGraph(ctx, corrID)
	if linkErr == nil && len(linkGraph.Links) > 0 {
		if len(out) == 0 {
			out = timelineEventsFromLinks(corrID, linkGraph)
		} else {
			for _, link := range linkGraph.Links {
				if covered[link.EntityID] {
					continue
				}
				corr := corrID.String()
				eventData, _ := json.Marshal(map[string]interface{}{
					"doc_no": link.DocNo,
					"stage":  link.Stage,
					"status": link.Status,
				})
				out = append(out, TimelineEvent{
					ID:            link.EntityID + "_snapshot",
					EventType:     link.EntityType + "_snapshot",
					AggregateType: link.EntityType,
					AggregateID:   link.EntityID,
					CorrelationID: &corr,
					EventData:     eventData,
					OccurredAt:    link.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00"),
				})
			}
		}
	}

	if len(out) == 0 {
		return out
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].OccurredAt < out[j].OccurredAt
	})

	corr := corrID.String()
	for _, item := range out {
		if item.AggregateType == "correlation" {
			return out
		}
	}
	corrNode := TimelineEvent{
		ID:            corr,
		EventType:     "correlation",
		AggregateType: "correlation",
		AggregateID:   corr,
		CorrelationID: &corr,
		EventData:     json.RawMessage("{}"),
		OccurredAt:    out[0].OccurredAt,
	}
	return append([]TimelineEvent{corrNode}, out...)
}

func timelineEventsFromTrace(events []model.TraceabilityEvent) []TimelineEvent {
	out := make([]TimelineEvent, 0, len(events))
	for _, ev := range events {
		corr := ""
		if ev.CorrelationID != nil {
			corr = ev.CorrelationID.String()
		}
		item := TimelineEvent{
			ID:            ev.ID.String(),
			EventType:     ev.EventType,
			AggregateType: ev.AggregateType,
			AggregateID:   ev.AggregateID,
			EventData:     ev.EventData,
			OccurredAt:    ev.OccurredAt.Format("2006-01-02T15:04:05.000Z07:00"),
		}
		if corr != "" {
			item.CorrelationID = &corr
		}
		out = append(out, item)
	}
	return out
}

func timelineEventsFromLinks(corrID model.ID, lg *linkage.LinkGraph) []TimelineEvent {
	corr := corrID.String()
	out := make([]TimelineEvent, 0, len(lg.Links))
	for _, link := range lg.Links {
		eventData, _ := json.Marshal(map[string]interface{}{
			"doc_no": link.DocNo,
			"stage":  link.Stage,
			"status": link.Status,
		})
		out = append(out, TimelineEvent{
			ID:            link.EntityID + "_snapshot",
			EventType:     link.EntityType + "_snapshot",
			AggregateType: link.EntityType,
			AggregateID:   link.EntityID,
			CorrelationID: &corr,
			EventData:     eventData,
			OccurredAt:    link.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00"),
		})
	}
	return out
}

func (h *TraceabilityHandler) GetLinks(c *gin.Context) {
	idStr := c.Query("correlation_id")
	if idStr == "" {
		response.Error(c, http.StatusBadRequest, 400, "correlation_id 必填")
		return
	}
	corrID := model.NewID(idStr)
	if corrID.IsEmpty() {
		response.Error(c, http.StatusBadRequest, 400, "无效的 correlation_id")
		return
	}
	graph, err := h.linkage.BuildLinkGraph(c.Request.Context(), corrID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.OK(c, graph)
}
