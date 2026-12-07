package blockchain_client

import "net/http"

// NodeController exposes information about the running node.
type NodeController struct {
	service *NodeService
}

func NewNodeController(service *NodeService) *NodeController {
	return &NodeController{service: service}
}

func (controller *NodeController) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /nodes", controller.getNodeAddresses)
	mux.HandleFunc("GET /type", controller.getType)
}

func (controller *NodeController) getNodeAddresses(w http.ResponseWriter, r *http.Request) {
	nodes := controller.service.GetNodeAddresses()
	if nodes == nil {
		nodes = []string{}
	}

	writeJSON(w, http.StatusOK, nodesResponse{Nodes: nodes})
}

func (controller *NodeController) getType(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, nodeTypeResponse{Type: controller.service.GetType()})
}

type nodesResponse struct {
	Nodes []string `json:"nodes"`
}

type nodeTypeResponse struct {
	Type string `json:"type"`
}
