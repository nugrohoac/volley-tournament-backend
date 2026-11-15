package model

type Team struct {
	ID           uint64 `json:"id,omitempty"`
	TournamentID uint64 `json:"tournament_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Neighborhood string `json:"neighborhood,omitempty"`
	Logo         string `json:"logo,omitempty"`
	ManagerName  string `json:"manager_name,omitempty"`
	ManagerPhone string `json:"manager_phone,omitempty"`
	Audit
}
