import * as React from "react";
import {getSampleHomeData} from "../data/sampleHomeData";

function getGenreList(): string[] {
    const genres = getSampleHomeData().recentlyAddedTracks.map((track) => track.genre);
    return [...new Set(genres)].sort((a, b) => a.localeCompare(b));
}

export default function Genres() {
    const genres = getGenreList();

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Genres</h1>
                <p>All genres currently represented in the collection.</p>
            </header>
            <ul className="genre-list">
                {genres.map((genre) => (
                    <li key={genre} className="genre-list-item holo-frame">
                        {genre}
                    </li>
                ))}
            </ul>
        </div>
    );
}
