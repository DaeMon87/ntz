export type TrackData = {
    id: string;
    title: string;
    artist: string;
    album: string;
    duration: string;
    year: string;
    genre: string;
    coverArt: string | null;
};

export type ArtistData = {
    id: string;
    name: string;
    image: string | null;
};

export type AlbumData = {
    id: string;
    name: string;
    artist: string;
    year: string;
    coverArt: string | null;
};

export type HomeSampleData = {
    recentlyAddedTracks: TrackData[];
    recentlyAddedArtists: ArtistData[];
    recentlyAddedAlbums: AlbumData[];
};

/** Temporary sample data for the Home page until backend endpoints are wired. */
export function getSampleHomeData(): HomeSampleData {
    return {
        recentlyAddedTracks: [
            {
                id: "track-1",
                title: "Neon Drift",
                artist: "Circuit Bloom",
                album: "Afterglow Protocols",
                duration: "3:42",
                year: "2026",
                genre: "Synthwave",
                coverArt: "https://picsum.photos/seed/ntz-track-1/400/400",
            },
            {
                id: "track-2",
                title: "Glass Horizon",
                artist: "Lumen Parade",
                album: "Signal Mirror",
                duration: "4:11",
                year: "2025",
                genre: "Indie Electronic",
                coverArt: "https://picsum.photos/seed/ntz-track-2/400/400",
            },
            {
                id: "track-3",
                title: "Static Lullaby",
                artist: "Vapor Kin",
                album: "Soft Failures",
                duration: "2:58",
                year: "2026",
                genre: "Ambient",
                coverArt: null,
            },
            {
                id: "track-4",
                title: "Cipher Rain",
                artist: "Nova Assembly",
                album: "Encrypted Skies",
                duration: "5:04",
                year: "2024",
                genre: "Downtempo",
                coverArt: "https://picsum.photos/seed/ntz-track-4/400/400",
            },
            {
                id: "track-5",
                title: "Orbit Fault",
                artist: "Pale Antenna",
                album: "Docking Procedure",
                duration: "3:27",
                year: "2026",
                genre: "Electro",
                coverArt: null,
            },
            {
                id: "track-6",
                title: "Holo Avenue",
                artist: "Midnight Array",
                album: "City Grid",
                duration: "4:33",
                year: "2025",
                genre: "Synthpop",
                coverArt: "https://picsum.photos/seed/ntz-track-6/400/400",
            },
        ],
        recentlyAddedArtists: [
            {
                id: "artist-1",
                name: "Circuit Bloom",
                image: "https://picsum.photos/seed/ntz-artist-1/400/400",
            },
            {
                id: "artist-2",
                name: "Lumen Parade",
                image: "https://picsum.photos/seed/ntz-artist-2/400/400",
            },
            {
                id: "artist-3",
                name: "Vapor Kin",
                image: null,
            },
            {
                id: "artist-4",
                name: "Nova Assembly",
                image: "https://picsum.photos/seed/ntz-artist-4/400/400",
            },
            {
                id: "artist-5",
                name: "Pale Antenna",
                image: null,
            },
            {
                id: "artist-6",
                name: "Midnight Array",
                image: "https://picsum.photos/seed/ntz-artist-6/400/400",
            },
        ],
        recentlyAddedAlbums: [
            {
                id: "album-1",
                name: "Afterglow Protocols",
                artist: "Circuit Bloom",
                year: "2026",
                coverArt: "https://picsum.photos/seed/ntz-album-1/400/400",
            },
            {
                id: "album-2",
                name: "Signal Mirror",
                artist: "Lumen Parade",
                year: "2025",
                coverArt: "https://picsum.photos/seed/ntz-album-2/400/400",
            },
            {
                id: "album-3",
                name: "Soft Failures",
                artist: "Vapor Kin",
                year: "2026",
                coverArt: null,
            },
            {
                id: "album-4",
                name: "Encrypted Skies",
                artist: "Nova Assembly",
                year: "2024",
                coverArt: "https://picsum.photos/seed/ntz-album-4/400/400",
            },
            {
                id: "album-5",
                name: "Docking Procedure",
                artist: "Pale Antenna",
                year: "2026",
                coverArt: null,
            },
            {
                id: "album-6",
                name: "City Grid",
                artist: "Midnight Array",
                year: "2025",
                coverArt: "https://picsum.photos/seed/ntz-album-6/400/400",
            },
        ],
    };
}
