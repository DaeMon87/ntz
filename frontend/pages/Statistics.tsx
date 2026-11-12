import * as React from "react";
import {getAllAlbums, getAllArtists, getAllTracks} from "../data/sampleHomeData";

export default function Statistics() {
    const tracks = getAllTracks();
    const albums = getAllAlbums();
    const artists = getAllArtists();
    const genreCount = new Set(tracks.map((track) => track.genre)).size;

    const stats = [
        {label: "Tracks", value: tracks.length},
        {label: "Albums", value: albums.length},
        {label: "Artists", value: artists.length},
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
