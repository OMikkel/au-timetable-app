"use client"

import { Input } from "@/components/ui/input";
import { Card, CardContent } from "@/components/ui/card";
import Link from "next/link";
import { useEffect, useState } from "react";
import { useDebouncedCallback } from "use-debounce";

export type Room = {
    string2: string;
    string3: string;
}

type Location = {
    names: { name: string }[];
    address: string;
    latitude: number;
    longitude: number;
}

type BuildingWithDistance = {
    location: Location;
    distance: number;
}

export default function Home() {
    const [rooms, setRooms] = useState<Room[]>([])
    const [isSearching, setIsSearching] = useState(false)
    const [hasSearched, setHasSearched] = useState(false)
    const [favorites, setFavorites] = useState<Room[]>([])
    const [searchTerm, setSearchTerm] = useState("")
    const [nearestBuildings, setNearestBuildings] = useState<{ number: string; name: string; distance: number }[]>([])

    // Load favorites on mount and listen for storage changes
    useEffect(() => {
        const loadFavorites = () => {
            const storedFavorites = JSON.parse(localStorage.getItem('favoriteRooms') || '[]');
            setFavorites(storedFavorites);
        };
        
        loadFavorites();
        
        // Listen for storage changes
        window.addEventListener('storage', loadFavorites);
        window.addEventListener('focus', loadFavorites);
        
        // Request location and find nearest building
        findNearestBuilding();
        
        return () => {
            window.removeEventListener('storage', loadFavorites);
            window.removeEventListener('focus', loadFavorites);
        };
    // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const findNearestBuilding = async () => {
        if ('geolocation' in navigator) {
            try {
                const position = await new Promise<GeolocationPosition>((resolve, reject) => {
                    navigator.geolocation.getCurrentPosition(resolve, reject);
                });

                console.log('User position:', position);

                const userLat = position.coords.latitude;
                const userLon = position.coords.longitude;

                // Fetch locations.json
                const response = await fetch('/locations.json');
                const data = await response.json();
                const locations = data.locations || [];

                console.log('Loaded locations:', locations.length);

                // Calculate distances for all buildings with addresses
                const buildingsWithDistances: BuildingWithDistance[] = locations
                    .filter((location: Location) => location.address && location.latitude && location.longitude)
                    .map((location: Location) => ({
                        location,
                        distance: calculateDistance(
                            userLat,
                            userLon,
                            location.latitude,
                            location.longitude
                        )
                    }))
                    .sort((a: BuildingWithDistance, b: BuildingWithDistance) => a.distance - b.distance)
                    .slice(0, 5); // Get top 5 closest buildings

                console.log('Nearest buildings:', buildingsWithDistances);

                if (buildingsWithDistances.length > 0) {
                    // Extract building info from the closest buildings
                    const buildingData = buildingsWithDistances
                        .map((item: BuildingWithDistance) => {
                            const buildingMatch = item.location.names[0]?.name.match(/Bygning\s+(\d+)/);
                            if (buildingMatch) {
                                return {
                                    number: buildingMatch[1],
                                    name: item.location.names[0]?.name || '',
                                    distance: item.distance
                                };
                            }
                            return null;
                        })
                        .filter((item): item is { number: string; name: string; distance: number } => item !== null);

                    // Store nearest buildings for display
                    setNearestBuildings(buildingData);
                }
            } catch (error) {
                console.log('Location access denied or unavailable:', error);
            }
        }
    };

    const calculateDistance = (lat1: number, lon1: number, lat2: number, lon2: number): number => {
        const R = 6371; // Radius of the Earth in km
        const dLat = (lat2 - lat1) * Math.PI / 180;
        const dLon = (lon2 - lon1) * Math.PI / 180;
        const a = 
            Math.sin(dLat / 2) * Math.sin(dLat / 2) +
            Math.cos(lat1 * Math.PI / 180) * Math.cos(lat2 * Math.PI / 180) *
            Math.sin(dLon / 2) * Math.sin(dLon / 2);
        const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
        return R * c; // Distance in km
    };

    const handleSearch = useDebouncedCallback(async (search: string) => {
        if (!search.trim()) {
            setRooms([]);
            setHasSearched(false);
            setIsSearching(false);
            return;
        }

        setIsSearching(true);
        try {
            const response = await fetch("/api/rooms?search=" + search);
            if (!response.ok) {
                throw new Error("Failed to fetch rooms");
            }
            const data = await response.json();
            setRooms(data || []);
            setHasSearched(true);
        } catch (error) {
            console.error("Error fetching rooms:", error);
            setRooms([]);
        } finally {
            setIsSearching(false);
        }
    }, 300);

    const handleInputChange = (value: string) => {
        setSearchTerm(value);
        if (value.trim()) {
            setIsSearching(true);
        }
        handleSearch(value);
    };

    return (
        <div className="flex flex-col w-screen h-screen bg-linear-to-br from-background via-background to-muted/20">
            {/* Hero Section */}
            <div className="flex-1 overflow-y-auto">
                <div className="container mx-auto px-4 sm:px-6 py-6 sm:py-12">
                    <div className="max-w-3xl mx-auto">
                        {/* Header */}
                        <div className="text-center mb-8 sm:mb-12">
                            <div className="inline-flex items-center justify-center w-12 h-12 sm:w-16 sm:h-16 rounded-full bg-primary/10 mb-3 sm:mb-4">
                                <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-primary sm:w-8 sm:h-8">
                                    <rect width="18" height="18" x="3" y="4" rx="2" ry="2"/>
                                    <line x1="16" x2="16" y1="2" y2="6"/>
                                    <line x1="8" x2="8" y1="2" y2="6"/>
                                    <line x1="3" x2="21" y1="10" y2="10"/>
                                    <path d="M8 14h.01"/>
                                    <path d="M12 14h.01"/>
                                    <path d="M16 14h.01"/>
                                    <path d="M8 18h.01"/>
                                    <path d="M12 18h.01"/>
                                    <path d="M16 18h.01"/>
                                </svg>
                            </div>
                            <h1 className="text-3xl sm:text-4xl md:text-5xl font-bold mb-3 sm:mb-4 bg-clip-text text-transparent bg-linear-to-r from-foreground to-foreground/70 px-4">
                                AU Room Schedule Finder
                            </h1>
                            <p className="text-base sm:text-lg md:text-xl text-muted-foreground px-4">
                                Search for any room on AU to view its schedule and availability
                            </p>
                        </div>

                        {/* Recommendations Section */}
                        {nearestBuildings.length > 0 && (
                            <div className="mb-6 sm:mb-8">
                                <div className="flex items-center gap-2 mb-3 sm:mb-4">
                                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-blue-500 sm:w-5 sm:h-5">
                                        <path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z"/>
                                        <circle cx="12" cy="10" r="3"/>
                                    </svg>
                                    <h2 className="text-xl sm:text-2xl font-bold">Nearest Buildings</h2>
                                </div>
                                <div className="grid gap-3">
                                    {nearestBuildings.map((building, index) => (
                                        <button
                                            key={index}
                                            onClick={() => {
                                                setSearchTerm(building.number);
                                                setIsSearching(true);
                                                handleSearch(building.number);
                                                // Scroll to search bar
                                                document.getElementById('search')?.scrollIntoView({ 
                                                    behavior: 'smooth', 
                                                    block: 'center' 
                                                });
                                            }}
                                            className="group w-full cursor-pointer"
                                        >
                                            <Card className="shadow-md hover:shadow-xl transition-all duration-200 border-2 hover:border-blue-400 bg-linear-to-br from-background to-blue-50/30 cursor-pointer">
                                                <CardContent className="p-3 sm:p-4">
                                                    <div className="flex items-center justify-between">
                                                        <div className="flex items-center gap-2 sm:gap-3 min-w-0">
                                                            <div className="p-1.5 sm:p-2 rounded-lg bg-blue-100 group-hover:bg-blue-200 transition-colors shrink-0">
                                                                <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-blue-600 sm:w-6 sm:h-6">
                                                                    <path d="M13 4h3a2 2 0 0 1 2 2v14"/>
                                                                    <path d="M2 20h3"/>
                                                                    <path d="M13 20h9"/>
                                                                    <path d="M10 12v.01"/>
                                                                    <path d="M13 4.562v16.157a1 1 0 0 1-1.242.97L5 20V5.562a2 2 0 0 1 1.515-1.94l4-1A2 2 0 0 1 13 4.561Z"/>
                                                                </svg>
                                                            </div>
                                                            <div className="text-left min-w-0 flex-1">
                                                                <div className="font-semibold text-base sm:text-lg truncate">{building.name}</div>
                                                                <div className="text-xs sm:text-sm text-muted-foreground">
                                                                    {building.distance < 1 
                                                                        ? `${Math.round(building.distance * 1000)}m away`
                                                                        : `${building.distance.toFixed(1)}km away`
                                                                    }
                                                                </div>
                                                            </div>
                                                        </div>
                                                        <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-muted-foreground group-hover:text-blue-600 group-hover:translate-x-1 transition-all shrink-0 sm:w-5 sm:h-5">
                                                            <path d="m9 18 6-6-6-6"/>
                                                        </svg>
                                                    </div>
                                                </CardContent>
                                            </Card>
                                        </button>
                                    ))}
                                </div>
                            </div>
                        )}

                        {/* Favorites Section */}
                        {favorites.length > 0 && (
                            <div className="mb-6 sm:mb-8">
                                <div className="flex items-center gap-2 mb-3 sm:mb-4">
                                    <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-amber-500 sm:w-5 sm:h-5">
                                        <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
                                    </svg>
                                    <h2 className="text-xl sm:text-2xl font-bold">Your Favorites</h2>
                                </div>
                                <div className="grid gap-3">
                                    {favorites.map((room, index) => (
                                        <Room key={index} room={room} isFavorite={true} />
                                    ))}
                                </div>
                            </div>
                        )}

                        {/* Search Card */}
                        <Card className="shadow-xl border-2 mb-6 sm:mb-8 py-2">
                            <CardContent className="p-4 sm:p-6">
                                <div className="space-y-2 sm:space-y-3">
                                    <label htmlFor="search" className="text-xs sm:text-sm font-medium flex items-center gap-2">
                                        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="sm:w-4 sm:h-4">
                                            <circle cx="11" cy="11" r="8"/>
                                            <path d="m21 21-4.3-4.3"/>
                                        </svg>
                                        Search for a room
                                    </label>
                                    <div className="relative">
                                        <Input 
                                            id="search" 
                                            placeholder="Enter room name or number..." 
                                            value={searchTerm}
                                            onChange={(e) => handleInputChange(e.currentTarget.value)}
                                            className="h-11 sm:h-12 text-sm sm:text-base pr-10"
                                        />
                                        {isSearching && (
                                            <div className="absolute right-3 top-1/2 -translate-y-1/2">
                                                <svg className="animate-spin h-5 w-5 text-muted-foreground" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                                                    <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                                                    <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                                                </svg>
                                            </div>
                                        )}
                                    </div>
                                </div>
                            </CardContent>
                        </Card>

                        {/* Results Section */}
                        <div className="space-y-3">
                            {isSearching ? (
                                <div className="text-center py-12 text-muted-foreground">
                                    <div className="animate-pulse">Searching...</div>
                                </div>
                            ) : hasSearched && rooms.length === 0 ? (
                                <Card className="border-dashed">
                                    <CardContent className="pt-6">
                                        <div className="text-center py-8 text-muted-foreground">
                                            <svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="mx-auto mb-4 opacity-50">
                                                <circle cx="11" cy="11" r="8"/>
                                                <path d="m21 21-4.3-4.3"/>
                                            </svg>
                                            <p className="font-medium">No rooms found</p>
                                            <p className="text-sm mt-1">Try a different search term</p>
                                        </div>
                                    </CardContent>
                                </Card>
                            ) : rooms.length > 0 ? (
                                <>
                                    <div className="flex items-center justify-between mb-3 sm:mb-4">
                                        <h2 className="text-base sm:text-lg font-semibold text-muted-foreground">
                                            Found {rooms.length} {rooms.length === 1 ? 'room' : 'rooms'}
                                        </h2>
                                    </div>
                                    <div className="grid gap-3">
                                        {rooms.map((room, index) => (
                                            <Room key={index} room={room} />
                                        ))}
                                    </div>
                                </>
                            ) : null}
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}

function Room({ room, isFavorite = false }: { room: Room; isFavorite?: boolean }) {
    return (
        <Link href={"/schedule/"+room.string2 + "?name=" + encodeURIComponent(room.string3)}>
            <Card className={`transition-all hover:shadow-lg hover:scale-[1.02] cursor-pointer border-2 hover:border-primary/50 ${
                isFavorite ? 'bg-amber-500/5 border-amber-500/20' : ''
            }`}>
                <CardContent className="p-3 sm:p-4">
                    <div className="flex items-center justify-between">
                        <div className="flex items-center gap-2 sm:gap-3 min-w-0 flex-1">
                            <div className={`w-8 h-8 sm:w-10 sm:h-10 rounded-lg flex items-center justify-center shrink-0 ${
                                isFavorite ? 'bg-amber-500/10' : 'bg-primary/10'
                            }`}>
                                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className={`${isFavorite ? 'text-amber-500' : 'text-primary'} sm:w-5 sm:h-5`}>
                                    <path d="M13 4h3a2 2 0 0 1 2 2v14"/>
                                    <path d="M2 20h3"/>
                                    <path d="M13 20h9"/>
                                    <path d="M10 12v.01"/>
                                    <path d="M13 4.562v16.157a1 1 0 0 1-1.242.97L5 20V5.562a2 2 0 0 1 1.515-1.94l4-1A2 2 0 0 1 13 4.561Z"/>
                                </svg>
                            </div>
                            <div className="min-w-0 flex-1">
                                <div className="flex items-center gap-1.5 sm:gap-2">
                                    <h3 className="text-base sm:text-lg font-semibold truncate">{room.string3}</h3>
                                    {isFavorite && (
                                        <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="currentColor" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-amber-500 shrink-0 sm:w-3.5 sm:h-3.5">
                                            <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
                                        </svg>
                                    )}
                                </div>
                                <p className="text-xs sm:text-sm text-muted-foreground truncate">Room ID: {room.string2}</p>
                            </div>
                        </div>
                        <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" className="text-muted-foreground shrink-0 sm:w-5 sm:h-5">
                            <path d="m9 18 6-6-6-6"/>
                        </svg>
                    </div>
                </CardContent>
            </Card>
        </Link>
    );
}
