import * as React from "react";
import type {ArtistData} from "../data/sampleHomeData";
import artistPlaceholder from "../assets/placeholders/artist-placeholder.svg";

type ArtistCardProps = {
    artist: ArtistData;
};

export default function ArtistCard({artist}: ArtistCardProps) {
    const imageSrc = artist.image || artistPlaceholder;

    return (
        <article className="media-card artist-card card card-holo purple">
            <div className="media-card-thumb artist-thumb media-anim-image">
                <img
                    src={imageSrc}
                    alt={artist.image ? artist.name : "Artist placeholder"}
                    loading="lazy"
                />
            </div>
            <div className="media-card-body">
                <h5 className="media-card-title media-anim-title" title={artist.name}>
                    {artist.name}
                </h5>
            </div>
        </article>
    );
}
