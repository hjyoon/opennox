package legacy

type statsRNGOriginal262 struct {
	Original string `json:"original_sha256"`
	Constant string `json:"constant_hex"`
	CRT      uint32 `json:"crt_control"`
	Game     uint32 `json:"game_control"`
	Rows     []struct {
		Pattern   uint32 `json:"pattern"`
		Ready     uint32 `json:"ready"`
		Seed      uint32 `json:"seed"`
		I         uint32 `json:"index_i"`
		J         uint32 `json:"index_j"`
		Draws     uint32 `json:"draws"`
		Initial   string `json:"initial_hex"`
		Final     string `json:"final_hex"`
		FinalSeed uint32 `json:"final_seed"`
		Values    string `json:"values_sha256"`
		States    string `json:"states_sha256"`
		Trace     string `json:"trace_sha256"`
	} `json:"rows"`
}
