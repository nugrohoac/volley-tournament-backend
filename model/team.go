package model

type Team struct {
	ID           uint64 `json:"id"`
	TournamentID uint64 `json:"tournament_id"`
	Name         string `json:"name"`
	Logo         string `json:"logo"`
	ManagerName  string `json:"manager_name"`
	ManagerPhone string `json:"manager_phone"`
	Audit
}
