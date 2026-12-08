package authorization

type PolicyPathResponse struct {
	Paths []CasbinInfo `json:"paths"`
}
