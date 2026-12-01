package domain

type Resume struct {
	Email        Nullable[string]  `json:"email"`
	Phone        Nullable[string]  `json:"phone"`
	Salary       Nullable[float64] `json:"salary"`
	SalarySuffix Nullable[string]  `json:"salarySuffix"`
	FullName     Nullable[string]  `json:"fullName"`
	Residence    Nullable[string]  `json:"residence"`
	Summary      Nullable[string]  `json:"summary"`
}

type Project struct {
	Link   Nullable[string] `json:"link"`
	Name   Nullable[string] `json:"name"`
	Points string           `json:"points"`
}

type Experience struct {
	Company     Nullable[string] `json:"company"`
	StartDate   Nullable[string] `json:"startDate"`
	EndDate     Nullable[string] `json:"endDate"`
	Achievement string           `json:"achievement"`
	Position    Nullable[string] `json:"position"`
	Location    Nullable[string] `json:"location"`
}

type Education struct {
	University  Nullable[string] `json:"university"`
	StartDate   Nullable[string] `json:"startDate"`
	EndDate     Nullable[string] `json:"endDate"`
	Achievement string           `json:"achievement"`
}

type Proficiency struct {
	Level int              `json:"level"`
	Name  Nullable[string] `json:"name"`
}

type Skill struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type CV struct {
	Resume        Resume        `json:"resume"`
	Projects      []Project     `json:"projects"`
	Experiences   []Experience  `json:"experiences"`
	Education     []Education   `json:"education"`
	Proficiencies []Proficiency `json:"proficiencies"`
	Skills        []Skill       `json:"skills"`
}
