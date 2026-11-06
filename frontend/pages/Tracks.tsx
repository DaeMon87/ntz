import * as React from "react";
import TrackCard from "../components/TrackCard";
import {getSampleHomeData} from "../data/sampleHomeData";

export default function Tracks() {
    const {recentlyAddedTracks} = getSampleHomeData();

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Tracks</h1>
                <p>Browse track details from the collection.</p>
            </header>
            <div className="page-card-grid">
                {recentlyAddedTracks.map((track) => (
                    <TrackCard key={track.id} track={track} />
                ))}
            </div>
        </div>
    );
}
