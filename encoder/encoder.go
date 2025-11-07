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

type ScheduleDateRange struct {
	From ScheduleDate
	To   ScheduleDate
}
type ScheduleDate struct {
	Day   string
	Month string
	Year  string
}

func (e *Encoder) EncodeGetScheduleCall(dateRange ScheduleDateRange) string {
	return "7|0|8|" + e.ModuleBase + "|" + e.Permutation + "|nl.eveoh.mytimetable.web.gwt.shared.rpc.ScheduleService|getSchedule|nl.eveoh.threetengwt.LocalDateRange/1459284207|java.lang.String/2004016611|Z|nl.eveoh.threetengwt.LocalDate/883479684|1|2|3|4|5|5|6|7|7|7|5|8|" + dateRange.To.Day + "|" + dateRange.To.Month + "|" + dateRange.To.Year + "|8|" + dateRange.From.Day + "|" + dateRange.From.Month + "|" + dateRange.From.Year + "|0|1|0|0|"
}

func (e *Encoder) EncodeSubscribeRoomCall(room string) string {
	return "7|0|11|" + e.ModuleBase + "|" + e.Permutation + "|nl.eveoh.mytimetable.web.gwt.shared.rpc.ScheduleService|addSubscriptions|java.util.Map|Z|java.util.HashMap/1797211028|nl.eveoh.mytimetable.web.gwt.shared.gdto.TimetableDescriptorGDTO/1982993832|java.util.Collections$EmptySet/3523698179|2020!room!" + room + "|java.util.HashSet/3273092938|1|2|3|4|2|5|6|7|1|8|9|-3|10|-3|11|0|1|"
}

func (e *Encoder) EncodeUnsubscribeRoomCall(room string) string {
	return "7|0|6|" + e.ModuleBase + "|" + e.Permutation + "|nl.eveoh.mytimetable.web.gwt.shared.rpc.ScheduleService|removeSubscription|java.lang.String/2004016611|2020!room!" + room + "|1|2|3|4|1|5|6|"
}
