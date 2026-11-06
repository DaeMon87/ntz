import * as React from "react";
import AlbumCard from "../components/AlbumCard";
import ArtistCard from "../components/ArtistCard";
import HomeSection from "../components/HomeSection";
import TrackCard from "../components/TrackCard";
import {getSampleHomeData} from "../data/sampleHomeData";

export default function Home() {
    const {recentlyAddedTracks, recentlyAddedArtists, recentlyAddedAlbums} = getSampleHomeData();

    return (
        <div className="home-page recommendations-container">
            <header className="home-brand">
                <img
                    className="home-brand-logo"
                    src="/assets/img/ntz_hero_logo.png"
                    alt="Ntz"
                />
            </header>

            <HomeSection title="Recently Added Tracks" viewAllTo="/tracks">
                {recentlyAddedTracks.map((track) => (
                    <TrackCard key={track.id} track={track} />
                ))}
            </HomeSection>

            <HomeSection title="Recently Added Artists" viewAllTo="/artists">
                {recentlyAddedArtists.map((artist) => (
                    <ArtistCard key={artist.id} artist={artist} />
                ))}
            </HomeSection>

            <HomeSection title="Recently Added Albums" viewAllTo="/albums">
                {recentlyAddedAlbums.map((album) => (
                    <AlbumCard key={album.id} album={album} />
                ))}
            </HomeSection>
        </div>
    );
}
