import * as React from "react";
import ArtistCard from "../components/ArtistCard";
import {getSampleHomeData} from "../data/sampleHomeData";

export default function Artists() {
    const {recentlyAddedArtists} = getSampleHomeData();

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Artists</h1>
                <p>Browse artist and band information from the collection.</p>
            </header>
            <div className="page-card-grid">
                {recentlyAddedArtists.map((artist) => (
                    <ArtistCard key={artist.id} artist={artist} />
                ))}
            </div>
        </div>
    );
}
