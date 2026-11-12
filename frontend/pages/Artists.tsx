import * as React from "react";
import ArtistCard from "../components/ArtistCard";
import {getAllArtists} from "../data/sampleHomeData";

export default function Artists() {
    const artists = getAllArtists();

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Artists</h1>
                <p>Browse artist and band information from the collection.</p>
            </header>
            <div className="page-card-grid">
                {artists.map((artist) => (
                    <ArtistCard key={artist.id} artist={artist} />
                ))}
            </div>
        </div>
    );
}
