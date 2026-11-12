import * as React from "react";
import AlbumCard from "../components/AlbumCard";
import {getAllAlbums} from "../data/sampleHomeData";

export default function Albums() {
    const albums = getAllAlbums();

    return (
        <div className="page-shell">
            <header className="page-header">
                <h1>Albums</h1>
                <p>Browse album information from the collection.</p>
            </header>
            <div className="page-card-grid">
                {albums.map((album) => (
                    <AlbumCard key={album.id} album={album} />
                ))}
            </div>
        </div>
    );
}
