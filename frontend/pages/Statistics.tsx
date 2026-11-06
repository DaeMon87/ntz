import * as React from "react";
import {getSampleHomeData} from "../data/sampleHomeData";

export default function Statistics() {
    const data = getSampleHomeData();
    const genreCount = new Set(data.recentlyAddedTracks.map((track) => track.genre)).size;

    const stats = [
        {label: "Tracks", value: data.recentlyAddedTracks.length},
        {label: "Albums", value: data.recentlyAddedAlbums.length},
        {label: "Artists", value: data.recentlyAddedArtists.length},
        {label: "Genres", value: genreCount},
    ];

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Statistics</h1>
                <p>Overview metrics for the music collection.</p>
            </header>
            <div className="stats-grid">
                {stats.map((stat) => (
                    <article key={stat.label} className="stats-card card card-holo">
                        <p className="stats-value">{stat.value}</p>
                        <h2 className="stats-label">{stat.label}</h2>
                    </article>
                ))}
            </div>
        </div>
    );
}
