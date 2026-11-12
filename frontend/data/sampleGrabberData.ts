export type GrabberSearchResult = {
    id: string;
    title: string;
    thumbnail: string;
};

export type GrabberQueueItem = {
    id: string;
    title: string;
    status: "queued" | "downloading" | "done";
};

/** Static sample YouTube-style results shown after any search submit. */
export function getSampleGrabberResults(): GrabberSearchResult[] {
    return [
        {
            id: "yt-1",
            title: "Neon Drift — Circuit Bloom (Official Audio)",
            thumbnail: "https://picsum.photos/seed/ntz-grab-1/320/180",
        },
        {
            id: "yt-2",
            title: "Glass Horizon Live Session from Signal Mirror Tour",
            thumbnail: "https://picsum.photos/seed/ntz-grab-2/320/180",
        },
        {
            id: "yt-3",
            title: "Static Lullaby Ambient Mix",
            thumbnail: "https://picsum.photos/seed/ntz-grab-3/320/180",
        },
        {
            id: "yt-4",
            title: "Cipher Rain Visualizer — Nova Assembly",
            thumbnail: "https://picsum.photos/seed/ntz-grab-4/320/180",
        },
    ];
}

export function getSampleGrabberQueue(): GrabberQueueItem[] {
    return [
        {
            id: "queue-1",
            title: "Orbit Fault (Audio)",
            status: "downloading",
        },
        {
            id: "queue-2",
            title: "Holo Avenue Remaster",
            status: "queued",
        },
    ];
}

export function truncateTitle(title: string, maxLength = 20): string {
    if (title.length <= maxLength) {
        return title;
    }
    return `${title.slice(0, maxLength)}...`;
}
