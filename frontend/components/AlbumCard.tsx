import * as React from "react";
import {Link} from "react-router-dom";
import type {AlbumData} from "../data/sampleHomeData";
import trackPlaceholder from "../assets/placeholders/track-placeholder.svg";

type AlbumCardProps = {
    album: AlbumData;
};

export default function AlbumCard({album}: AlbumCardProps) {
    const coverSrc = album.coverArt || trackPlaceholder;

    return (
        <Link to={`/albums/${album.id}`} className="media-card-link">
            <article className="media-card album-card card card-holo green">
                <div className="media-card-thumb media-anim-image">
                    <img
                        src={coverSrc}
                        alt={album.coverArt ? `${album.name} cover art` : "Album cover placeholder"}
                        loading="lazy"
                    />
                </div>
                <div className="media-card-body">
                    <h5 className="media-card-title media-anim-title" title={album.name}>
                        {album.name}
                    </h5>
                    <p className="media-card-meta media-anim-meta" title={album.artist}>
                        {album.artist}
                        {album.year ? ` · ${album.year}` : ""}
                    </p>
                </div>
            </article>
        </Link>
    );
}
