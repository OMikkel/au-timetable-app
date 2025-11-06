package encoder

type Encoder struct {
	ModuleBase  string
	Permutation string
}

func NewEncoder(mobuleBase string, permutation string) *Encoder {
	return &Encoder{
		ModuleBase:  mobuleBase,
		Permutation: permutation,
	}
}
func (e *Encoder) EncodeGetTimeTablesCall(searchTerm string) string {
	return "7|0|10|" + e.ModuleBase + "|" + e.Permutation + "|nl.eveoh.mytimetable.web.gwt.shared.rpc.ScheduleService|getTimetables|java.lang.String/2004016611|java.util.List|2020|room|java.util.ArrayList/4159755760|" + searchTerm + "|1|2|3|4|4|5|5|6|5|7|8|9|0|10|"
}
