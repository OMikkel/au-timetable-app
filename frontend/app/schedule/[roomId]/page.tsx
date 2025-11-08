"use client"

import { Room } from "@/app/page";
import CalendarWithTimezone from "@/components/CalendarWithTimezone";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { formatDateRange } from "little-date"
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { use, useEffect, useMemo, useState } from "react"

type Schedule = Event[]
type Event = {
    "boolean1": boolean,
    "boolean2": boolean,
    "boolean3": boolean,
    "courseId": string,
    "department": {
        "object1": Record<string, unknown>,
        "string1": string,
        "string2": string,
        "string3": string
    },
    "endDate": {
        "object1": null,
        "offsetDate": {
            "localDateTime": {
                "localDate": {
                    "day": number,
                    "month": number,
                    "year": number
                },
                "localTime": {
                    "hour": number,
                    "minute": number,
                    "second": number
                }
            },
            "zoneOffset": number
        }
    },
    "eventType": {
        "color": {
            "blue": number,
            "green": number,
            "red": number
        },
        "group": {
            "object1": Record<string, unknown>,
            "object2": null,
            "string1": string,
            "string2": string
        },
        "object1": Record<string, unknown>,
        "string1": string,
        "string2": string,
        "string3": string
    },
    "object1": Record<string, unknown>,
    "object10": number,
    "object11": null,
    "object12": null,
    "object13": null,
    "object14": null,
    "object15": {
        "ModuleName": string,
        "ModuleUser2": string,
        "NoPublishStaff": boolean,
        "NoPublishStudent": boolean
    },
    "object16": null,
    "object2": null,
    "object3": null,
    "object4": null,
    "object5": null,
    "object6": null,
    "object7": string,
    "object8": null,
    "object9": null,
    "startDate": {
        "object1": null,
        "offsetDate": {
            "localDateTime": {
                "localDate": {
                    "day": number,
                    "month": number,
                    "year": number
                },
                "localTime": {
                    "hour": number,
                    "minute": number,
                    "second": number
                }
            },
            "zoneOffset": number
        }
    },
    "string1": string,
    "string2": string
}

type ScheduleInterval = {
    from: ScheduleDate,
    to: ScheduleDate
}

type ScheduleDate = {
    day: number,
    month: number,
    year: number
}


export default function Page({ params }: { params: Promise<{ roomId: string }> }) {
    const queryParams = useSearchParams();
    const name = queryParams.get('name') || '';
    const {roomId} = use(params) as {roomId: string};
    const room: Room = useMemo(() => {
        return {
            string2: roomId,
            string3: name
        }
    }, [roomId, name])
    const [schedule, setSchedule] = useState<Schedule | null>(null)
    const [isFavorite, setIsFavorite] = useState(false)
    const currentDate = new Date();
    const [date, setDate] = useState<Date>(currentDate);
    const [dateRange, setDateRange] = useState<ScheduleInterval>({from: {day: currentDate.getDate(), month: currentDate.getMonth() + 1, year: currentDate.getFullYear()}, to: {day: currentDate.getDate() + 1, month: currentDate.getMonth() + 1, year: currentDate.getFullYear()}})

    useEffect(() => {
        // async function fetchRoom() {
        //     try {
        //         if (!roomId) return;
        //         const response = await fetch("http://localhost:8080/rooms?search=" + roomId);
        //         const data = await response.json();
        //         if (data.length > 0) {
        //             setRoom(data[0]);
        //         }else{
        //             throw new Error("Room not found");
        //         }
        //     } catch (error) {
        //         console.error("Error fetching room:", error);
        //         throw new Error("Failed to fetch room", { cause: error });
        //     }
        // }

        // fetchRoom();

        // Check if room is in favorites
        function loadRoomFromFavorites() {
            const favorites = JSON.parse(localStorage.getItem('favoriteRooms') || '[]');
            setIsFavorite(favorites.some((fav: Room) => fav.string2 === roomId));
        }
        loadRoomFromFavorites();
    }, [roomId])

    useEffect(() => {
        async function fetchSchedule() {
            if (!roomId) return;
            try {
                const response = await fetch(`/api/schedule?room=${roomId}&from=${dateRange.from.day}:${dateRange.from.month}:${dateRange.from.year}&to=${dateRange.to.day}:${dateRange.to.month}:${dateRange.to.year}`);
                if (!response.ok) {
                    throw new Error("Failed to fetch schedule");
                }
                const data = await response.json();
                setSchedule(data);
            } catch (error) {
                console.error("Error fetching schedule:", error);
                throw new Error("Failed to fetch schedule", { cause: error });
            }
        }
        fetchSchedule();
    }, [roomId, dateRange])

    const handleDateChange = (date: Date | undefined) => {
        if (!date) return;
        setDate(date);
        setDateRange({
            from: {day: date.getDate(), month: date.getMonth() + 1, year: date.getFullYear()},
            to: {day: date.getDate() + 1, month: date.getMonth() + 1, year: date.getFullYear()}
        });
    }

    const padNumber = (num: number, size: number) => {
        let s = num.toString();
        while (s.length < size) s = "0" + s;
        return s;
    }

    const formatTimeUntil = (minutes: number) => {
        if (minutes < 60) {
            return `${minutes} min`;
        } else if (minutes < 1440) { // Less than 24 hours
            const hours = Math.floor(minutes / 60);
            const mins = minutes % 60;
            if (mins === 0) {
                return `${hours}h`;
            }
            return `${hours}h ${mins}m`;
        } else { // 24 hours or more
            const days = Math.floor(minutes / 1440);
            const hours = Math.floor((minutes % 1440) / 60);
            if (hours === 0) {
                return `${days}d`;
            }
            return `${days}d ${hours}h`;
        }
    }

    const toggleFavorite = () => {
        if (!room) return;
        
        const favorites = JSON.parse(localStorage.getItem('favoriteRooms') || '[]');
        const existingIndex = favorites.findIndex((fav: Room) => fav.string2 === room.string2);
        
        if (existingIndex >= 0) {
            favorites.splice(existingIndex, 1);
            setIsFavorite(false);
        } else {
            favorites.push(room);
            setIsFavorite(true);
        }
        
        localStorage.setItem('favoriteRooms', JSON.stringify(favorites));
    }

    return (
        <div className="flex flex-col w-screen h-screen bg-linear-to-br from-background via-background to-muted/20">
            {/* Header with back button and favorite */}
            <div className="sticky top-0 z-10 bg-background/95 backdrop-blur-md border-b shadow-sm">
                <div className="container mx-auto px-3 sm:px-4 py-3 sm:py-4">
                    <div className="flex items-center justify-between gap-2">
                        <Link 
                            href={`/`} 
                            className="inline-flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg bg-primary text-primary-foreground hover:bg-primary/90 transition-colors font-medium shadow-sm text-sm sm:text-base"
                        >
                            <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="sm:w-4 sm:h-4">
                                <path d="m15 18-6-6 6-6"/>
                            </svg>
                            <span className="hidden xs:inline">Back to search</span>
                            <span className="xs:hidden">Back</span>
                        </Link>
                        
                        <div className="flex items-center gap-2 sm:gap-3">
                            {room && (
                                <div className="hidden md:flex items-center gap-2 text-sm text-muted-foreground">
                                    <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                                        <path d="M13 4h3a2 2 0 0 1 2 2v14"/>
                                        <path d="M2 20h3"/>
                                        <path d="M13 20h9"/>
                                        <path d="M10 12v.01"/>
                                        <path d="M13 4.562v16.157a1 1 0 0 1-1.242.97L5 20V5.562a2 2 0 0 1 1.515-1.94l4-1A2 2 0 0 1 13 4.561Z"/>
                                    </svg>
                                    <span className="font-medium">{room.string3}</span>
                                </div>
                            )}
                            <button
                                onClick={toggleFavorite}
                                className={`inline-flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg font-medium transition-all text-sm sm:text-base ${
                                    isFavorite 
                                        ? 'bg-amber-500/10 text-amber-700 dark:text-amber-400 border-2 border-amber-500/20 hover:bg-amber-500/20' 
                                        : 'bg-muted text-muted-foreground border-2 border-border hover:bg-muted/80'
                                }`}
                            >
                                <svg 
                                    xmlns="http://www.w3.org/2000/svg" 
                                    width="14" 
                                    height="14" 
                                    viewBox="0 0 24 24" 
                                    fill={isFavorite ? "currentColor" : "none"}
                                    stroke="currentColor" 
                                    strokeWidth="2" 
                                    strokeLinecap="round" 
                                    strokeLinejoin="round"
                                    className="sm:w-4 sm:h-4"
                                >
                                    <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
                                </svg>
                                <span className="hidden sm:inline">{isFavorite ? 'Saved' : 'Save'}</span>
                            </button>
                        </div>
                    </div>
                </div>
            </div>

            {/* Main content area with scroll */}
            <div className="flex-1 overflow-y-auto">
                <div className="container mx-auto px-3 sm:px-4 py-4 sm:py-8">
                    {!room ? (
                        <div className="flex items-center justify-center min-h-[400px]">
                            <div className="text-center">
                                <div className="animate-pulse text-muted-foreground mb-2 text-sm sm:text-base">Loading room details...</div>
                                <div className="text-xs sm:text-sm text-muted-foreground">{roomId}</div>
                            </div>
                        </div>
                    ) : (
                        <div className="max-w-7xl mx-auto">
                            {/* Room header */}
                            <div className="mb-6 sm:mb-8">
                                <div className="flex items-start justify-between gap-3 sm:gap-4 flex-wrap">
                                    <div>
                                        <h1 className="text-2xl sm:text-3xl md:text-4xl font-bold mb-1 sm:mb-2">{room.string3}</h1>
                                        <p className="text-sm sm:text-base md:text-lg text-muted-foreground">Room ID: {room.string2}</p>
                                    </div>
                                    {schedule && (() => {
                                        const now = new Date();
                                        const currentEvent = schedule.find(event => {
                                            const startDate = event.startDate.offsetDate.localDateTime.localDate;
                                            const startTime = event.startDate.offsetDate.localDateTime.localTime;
                                            const startDateTime = new Date(`${startDate.year}-${padNumber(startDate.month, 2)}-${padNumber(startDate.day, 2)}T${padNumber(startTime.hour, 2)}:${padNumber(startTime.minute, 2)}:${padNumber(startTime.second, 2)}`);
                                            const endDate = event.endDate.offsetDate.localDateTime.localDate;
                                            const endTime = event.endDate.offsetDate.localDateTime.localTime;
                                            const endDateTime = new Date(`${endDate.year}-${padNumber(endDate.month, 2)}-${padNumber(endDate.day, 2)}T${padNumber(endTime.hour, 2)}:${padNumber(endTime.minute, 2)}:${padNumber(endTime.second, 2)}`);
                                            return now >= startDateTime && now <= endDateTime;
                                        });

                                        const nextEvent = schedule.find(event => {
                                            const startDate = event.startDate.offsetDate.localDateTime.localDate;
                                            const startTime = event.startDate.offsetDate.localDateTime.localTime;
                                            const startDateTime = new Date(`${startDate.year}-${padNumber(startDate.month, 2)}-${padNumber(startDate.day, 2)}T${padNumber(startTime.hour, 2)}:${padNumber(startTime.minute, 2)}:${padNumber(startTime.second, 2)}`);
                                            return now < startDateTime;
                                        });

                                        if (currentEvent) {
                                            const endDate = currentEvent.endDate.offsetDate.localDateTime.localDate;
                                            const endTime = currentEvent.endDate.offsetDate.localDateTime.localTime;
                                            const endDateTime = new Date(`${endDate.year}-${padNumber(endDate.month, 2)}-${padNumber(endDate.day, 2)}T${padNumber(endTime.hour, 2)}:${padNumber(endTime.minute, 2)}:${padNumber(endTime.second, 2)}`);
                                            const minutesLeft = Math.round((endDateTime.getTime() - now.getTime()) / (1000 * 60));
                                            
                                            return (
                                                <div className="flex flex-col gap-1.5 sm:gap-2">
                                                    <div className="inline-flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg bg-red-500/10 border-2 border-red-500/20 text-red-700 dark:text-red-400 font-semibold text-sm sm:text-base">
                                                        <div className="w-1.5 h-1.5 sm:w-2 sm:h-2 rounded-full bg-red-500 animate-pulse"></div>
                                                        Occupied
                                                    </div>
                                                    <p className="text-[10px] sm:text-xs text-muted-foreground text-right">
                                                        Free in {formatTimeUntil(minutesLeft)}
                                                    </p>
                                                </div>
                                            );
                                        } else if (nextEvent) {
                                            const startDate = nextEvent.startDate.offsetDate.localDateTime.localDate;
                                            const startTime = nextEvent.startDate.offsetDate.localDateTime.localTime;
                                            const startDateTime = new Date(`${startDate.year}-${padNumber(startDate.month, 2)}-${padNumber(startDate.day, 2)}T${padNumber(startTime.hour, 2)}:${padNumber(startTime.minute, 2)}:${padNumber(startTime.second, 2)}`);
                                            const minutesUntil = Math.round((startDateTime.getTime() - now.getTime()) / (1000 * 60));
                                            
                                            return (
                                                <div className="flex flex-col gap-1.5 sm:gap-2">
                                                    <div className="inline-flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg bg-green-500/10 border-2 border-green-500/20 text-green-700 dark:text-green-400 font-semibold text-sm sm:text-base">
                                                        <div className="w-1.5 h-1.5 sm:w-2 sm:h-2 rounded-full bg-green-500"></div>
                                                        Available
                                                    </div>
                                                    <p className="text-[10px] sm:text-xs text-muted-foreground text-right">
                                                        Next: {formatTimeUntil(minutesUntil)}
                                                    </p>
                                                </div>
                                            );
                                        } else {
                                            return (
                                                <div className="inline-flex items-center gap-1.5 sm:gap-2 px-3 sm:px-4 py-1.5 sm:py-2 rounded-lg bg-green-500/10 border-2 border-green-500/20 text-green-700 dark:text-green-400 font-semibold text-sm sm:text-base">
                                                    <div className="w-1.5 h-1.5 sm:w-2 sm:h-2 rounded-full bg-green-500"></div>
                                                    Available
                                                </div>
                                            );
                                        }
                                    })()}
                                </div>
                            </div>

                            {/* Schedule section */}
                            <div className="grid lg:grid-cols-[auto_1fr] gap-4 sm:gap-6 lg:gap-8 items-start">
                                {/* Calendar */}
                                <Card className="shadow-lg">
                                    <CardHeader className="p-4 sm:p-6">
                                        <h2 className="text-lg sm:text-xl font-semibold">Select Date</h2>
                                    </CardHeader>
                                    <CardContent className="p-4 sm:p-6">
                                        <div className="border rounded-xl">
                                            <CalendarWithTimezone date={date} setDate={handleDateChange} />
                                        </div>
                                    </CardContent>
                                </Card>

                                {/* Events list */}
                                <Card className="shadow-lg">
                                    <CardHeader>
                                        <h2 className="text-xl font-semibold">
                                            Schedule for {date.toLocaleDateString('da-DK', { 
                                                weekday: 'long', 
                                                year: 'numeric', 
                                                month: 'long', 
                                                day: 'numeric' 
                                            })}
                                        </h2>
                                    </CardHeader>
                                    <CardContent className="p-4 sm:p-6">
                                        {!schedule ? (
                                            <div className="flex items-center justify-center py-8 sm:py-12">
                                                <div className="animate-pulse text-muted-foreground text-sm sm:text-base">Loading schedule...</div>
                                            </div>
                                        ) : (
                                            <div className="space-y-2 sm:space-y-3">
                                                {schedule.length === 0 ? (
                                                    <div className="text-center py-12 text-muted-foreground">
                                                        <svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="mx-auto mb-4 opacity-50">
                                                            <rect width="18" height="18" x="3" y="4" rx="2" ry="2"/>
                                                            <line x1="16" x2="16" y1="2" y2="6"/>
                                                            <line x1="8" x2="8" y1="2" y2="6"/>
                                                            <line x1="3" x2="21" y1="10" y2="10"/>
                                                        </svg>
                                                        <p className="font-medium">No events scheduled</p>
                                                        <p className="text-sm mt-1">This room has no bookings for the selected date.</p>
                                                    </div>
                                                ) : (
                                                    <div className="space-y-3">
                                                        {schedule.map((event, index) => {
                                                            const startDate = event.startDate.offsetDate.localDateTime.localDate
                                                            const startTime = event.startDate.offsetDate.localDateTime.localTime
                                                            const startDateTime = new Date(`${startDate.year}-${padNumber(startDate.month, 2)}-${padNumber(startDate.day, 2)}T${padNumber(startTime.hour, 2)}:${padNumber(startTime.minute, 2)}:${padNumber(startTime.second, 2)}`)
                                                            const endDate = event.endDate.offsetDate.localDateTime.localDate
                                                            const endTime = event.endDate.offsetDate.localDateTime.localTime
                                                            const endDateTime = new Date(`${endDate.year}-${padNumber(endDate.month, 2)}-${padNumber(endDate.day, 2)}T${padNumber(endTime.hour, 2)}:${padNumber(endTime.minute, 2)}:${padNumber(endTime.second, 2)}`)
                                                            return (
                                                                <div
                                                                    key={index}
                                                                    className="bg-muted/50 hover:bg-muted transition-colors rounded-lg p-4 flex items-stretch gap-4 border border-border/50"
                                                                >
                                                                    <div 
                                                                        className="w-1 rounded-full shrink-0" 
                                                                        style={{backgroundColor: `rgb(${event.eventType.color.red}, ${event.eventType.color.green}, ${event.eventType.color.blue})`}}
                                                                    ></div>
                                                                    <div className="flex-1 min-w-0">
                                                                        <div className="font-semibold text-sm sm:text-base mb-1.5 sm:mb-2">{event.string1}</div>
                                                                        <div className="space-y-0.5 sm:space-y-1 text-xs sm:text-sm text-muted-foreground mb-2 sm:mb-3">
                                                                            <div className="flex items-center gap-1.5 sm:gap-2">
                                                                                <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="shrink-0 sm:w-3.5 sm:h-3.5">
                                                                                    <path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0Z"/>
                                                                                    <circle cx="12" cy="10" r="3"/>
                                                                                </svg>
                                                                                <span className="truncate">{event.department.string3}</span>
                                                                            </div>
                                                                            <div className="flex items-center gap-1.5 sm:gap-2">
                                                                                <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="shrink-0 sm:w-3.5 sm:h-3.5">
                                                                                    <path d="M8 2v4"/>
                                                                                    <path d="M16 2v4"/>
                                                                                    <rect width="18" height="18" x="3" y="4" rx="2"/>
                                                                                    <path d="M3 10h18"/>
                                                                                </svg>
                                                                                <span className="truncate">{event.eventType.string3}</span>
                                                                            </div>
                                                                        </div>
                                                                        <div className="inline-flex items-center gap-1.5 sm:gap-2 text-[10px] sm:text-xs font-medium px-2 sm:px-3 py-1 sm:py-1.5 bg-background rounded-md border">
                                                                            <svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="sm:w-3 sm:h-3">
                                                                                <circle cx="12" cy="12" r="10"/>
                                                                                <polyline points="12 6 12 12 16 14"/>
                                                                            </svg>
                                                                            <span className="whitespace-nowrap">{formatDateRange(startDateTime, endDateTime, {
                                                                                locale: "da-DK",
                                                                                timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone
                                                                            })}</span>
                                                                        </div>
                                                                    </div>
                                                                </div>
                                                            )
                                                        })}
                                                    </div>
                                                )}
                                            </div>
                                        )}
                                    </CardContent>
                                </Card>
                            </div>
                        </div>
                    )}
                </div>
            </div>
        </div>
    )
}