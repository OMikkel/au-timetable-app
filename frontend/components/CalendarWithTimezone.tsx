import { useState } from "react"
import { da } from "react-day-picker/locale"
import { Calendar } from "./ui/calendar"

export default function CalendarWithTimezone({date, setDate}: {date?: Date, setDate?: (date: Date | undefined) => void}) {
  const [timeZone] = useState<string>(() => Intl.DateTimeFormat().resolvedOptions().timeZone)

  return (
    <Calendar
      mode="single"
      selected={date}
      onSelect={setDate}
      timeZone={timeZone}
      locale={da}
    />
  )
}