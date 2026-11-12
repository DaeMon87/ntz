import * as React from "react";
import TrackCard from "../components/TrackCard";
import {getAllTracks} from "../data/sampleHomeData";

export default function Tracks() {
    const tracks = getAllTracks();

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Tracks</h1>
                <p>Browse track details from the collection.</p>
            </header>
            <div className="page-card-grid">
                {tracks.map((track) => (
                    <TrackCard key={track.id} track={track} />
                ))}
            </div>
        </div>
    );
}
