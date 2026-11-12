export type TrackData = {
    id: string;
    title: string;
    artist: string;
    artistId: string;
    album: string;
    albumId: string;
    trackNumber: number;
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
    artistId: string;
    year: string;
    coverArt: string | null;
};

export type HomeSampleData = {
    recentlyAddedTracks: TrackData[];
    recentlyAddedArtists: ArtistData[];
    recentlyAddedAlbums: AlbumData[];
};

const artists: ArtistData[] = [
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
];

const albums: AlbumData[] = [
    {
        id: "album-1",
        name: "Afterglow Protocols",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        year: "2026",
        coverArt: "https://picsum.photos/seed/ntz-album-1/400/400",
    },
    {
        id: "album-2",
        name: "Signal Mirror",
        artist: "Lumen Parade",
        artistId: "artist-2",
        year: "2025",
        coverArt: "https://picsum.photos/seed/ntz-album-2/400/400",
    },
    {
        id: "album-3",
        name: "Soft Failures",
        artist: "Vapor Kin",
        artistId: "artist-3",
        year: "2026",
        coverArt: null,
    },
    {
        id: "album-4",
        name: "Encrypted Skies",
        artist: "Nova Assembly",
        artistId: "artist-4",
        year: "2024",
        coverArt: "https://picsum.photos/seed/ntz-album-4/400/400",
    },
    {
        id: "album-5",
        name: "Docking Procedure",
        artist: "Pale Antenna",
        artistId: "artist-5",
        year: "2026",
        coverArt: null,
    },
    {
        id: "album-6",
        name: "City Grid",
        artist: "Midnight Array",
        artistId: "artist-6",
        year: "2025",
        coverArt: "https://picsum.photos/seed/ntz-album-6/400/400",
    },
    {
        id: "album-7",
        name: "Second Circuit",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        year: "2024",
        coverArt: "https://picsum.photos/seed/ntz-album-7/400/400",
    },
];

const tracks: TrackData[] = [
    {
        id: "track-1",
        title: "Neon Drift",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        album: "Afterglow Protocols",
        albumId: "album-1",
        trackNumber: 1,
        duration: "3:42",
        year: "2026",
        genre: "Synthwave",
        coverArt: "https://picsum.photos/seed/ntz-track-1/400/400",
    },
    {
        id: "track-1b",
        title: "Photon Fade",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        album: "Afterglow Protocols",
        albumId: "album-1",
        trackNumber: 2,
        duration: "4:05",
        year: "2026",
        genre: "Synthwave",
        coverArt: "https://picsum.photos/seed/ntz-track-1b/400/400",
    },
    {
        id: "track-1c",
        title: "Protocol Seven",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        album: "Afterglow Protocols",
        albumId: "album-1",
        trackNumber: 3,
        duration: "3:18",
        year: "2026",
        genre: "Synthwave",
        coverArt: null,
    },
    {
        id: "track-2",
        title: "Glass Horizon",
        artist: "Lumen Parade",
        artistId: "artist-2",
        album: "Signal Mirror",
        albumId: "album-2",
        trackNumber: 1,
        duration: "4:11",
        year: "2025",
        genre: "Indie Electronic",
        coverArt: "https://picsum.photos/seed/ntz-track-2/400/400",
    },
    {
        id: "track-2b",
        title: "Mirror Fault",
        artist: "Lumen Parade",
        artistId: "artist-2",
        album: "Signal Mirror",
        albumId: "album-2",
        trackNumber: 2,
        duration: "3:56",
        year: "2025",
        genre: "Indie Electronic",
        coverArt: "https://picsum.photos/seed/ntz-track-2b/400/400",
    },
    {
        id: "track-3",
        title: "Static Lullaby",
        artist: "Vapor Kin",
        artistId: "artist-3",
        album: "Soft Failures",
        albumId: "album-3",
        trackNumber: 1,
        duration: "2:58",
        year: "2026",
        genre: "Ambient",
        coverArt: null,
    },
    {
        id: "track-3b",
        title: "Warm Buffer",
        artist: "Vapor Kin",
        artistId: "artist-3",
        album: "Soft Failures",
        albumId: "album-3",
        trackNumber: 2,
        duration: "5:21",
        year: "2026",
        genre: "Ambient",
        coverArt: null,
    },
    {
        id: "track-4",
        title: "Cipher Rain",
        artist: "Nova Assembly",
        artistId: "artist-4",
        album: "Encrypted Skies",
        albumId: "album-4",
        trackNumber: 1,
        duration: "5:04",
        year: "2024",
        genre: "Downtempo",
        coverArt: "https://picsum.photos/seed/ntz-track-4/400/400",
    },
    {
        id: "track-4b",
        title: "Keystream",
        artist: "Nova Assembly",
        artistId: "artist-4",
        album: "Encrypted Skies",
        albumId: "album-4",
        trackNumber: 2,
        duration: "4:22",
        year: "2024",
        genre: "Downtempo",
        coverArt: "https://picsum.photos/seed/ntz-track-4b/400/400",
    },
    {
        id: "track-5",
        title: "Orbit Fault",
        artist: "Pale Antenna",
        artistId: "artist-5",
        album: "Docking Procedure",
        albumId: "album-5",
        trackNumber: 1,
        duration: "3:27",
        year: "2026",
        genre: "Electro",
        coverArt: null,
    },
    {
        id: "track-5b",
        title: "Airlock Hum",
        artist: "Pale Antenna",
        artistId: "artist-5",
        album: "Docking Procedure",
        albumId: "album-5",
        trackNumber: 2,
        duration: "2:49",
        year: "2026",
        genre: "Electro",
        coverArt: null,
    },
    {
        id: "track-6",
        title: "Holo Avenue",
        artist: "Midnight Array",
        artistId: "artist-6",
        album: "City Grid",
        albumId: "album-6",
        trackNumber: 1,
        duration: "4:33",
        year: "2025",
        genre: "Synthpop",
        coverArt: "https://picsum.photos/seed/ntz-track-6/400/400",
    },
    {
        id: "track-6b",
        title: "Block Party",
        artist: "Midnight Array",
        artistId: "artist-6",
        album: "City Grid",
        albumId: "album-6",
        trackNumber: 2,
        duration: "3:40",
        year: "2025",
        genre: "Synthpop",
        coverArt: "https://picsum.photos/seed/ntz-track-6b/400/400",
    },
    {
        id: "track-7",
        title: "Relay Ghost",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        album: "Second Circuit",
        albumId: "album-7",
        trackNumber: 1,
        duration: "3:55",
        year: "2024",
        genre: "Synthwave",
        coverArt: "https://picsum.photos/seed/ntz-track-7/400/400",
    },
    {
        id: "track-7b",
        title: "Copper Pulse",
        artist: "Circuit Bloom",
        artistId: "artist-1",
        album: "Second Circuit",
        albumId: "album-7",
        trackNumber: 2,
        duration: "4:08",
        year: "2024",
        genre: "Synthwave",
        coverArt: null,
    },
];

/** Temporary sample data for the Home page until backend endpoints are wired. */
export function getSampleHomeData(): HomeSampleData {
    return {
        recentlyAddedTracks: tracks.slice(0, 6),
        recentlyAddedArtists: artists,
        recentlyAddedAlbums: albums.slice(0, 6),
    };
}

export function getAllTracks(): TrackData[] {
    return tracks;
}

export function getAllArtists(): ArtistData[] {
    return artists;
}

export function getAllAlbums(): AlbumData[] {
    return albums;
}

export function getTrackById(id: string): TrackData | undefined {
    return tracks.find((track) => track.id === id);
}

export function getArtistById(id: string): ArtistData | undefined {
    return artists.find((artist) => artist.id === id);
}

export function getAlbumById(id: string): AlbumData | undefined {
    return albums.find((album) => album.id === id);
}

export function getTracksByAlbumId(albumId: string): TrackData[] {
    return tracks
        .filter((track) => track.albumId === albumId)
        .sort((a, b) => a.trackNumber - b.trackNumber);
}

export function getAlbumsByArtistId(artistId: string): AlbumData[] {
    return albums
        .filter((album) => album.artistId === artistId)
        .sort((a, b) => b.year.localeCompare(a.year) || a.name.localeCompare(b.name));
}

export function getTracksByArtistId(artistId: string): TrackData[] {
    return tracks.filter((track) => track.artistId === artistId);
}
