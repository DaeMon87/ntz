import * as React from "react";
import * as ReactDOM from "react-dom/client";
import {BrowserRouter, Route, Routes} from "react-router-dom";
import AppLayout from "./components/AppLayout";
import About from "./pages/About";
import AlbumDetail from "./pages/AlbumDetail";
import Albums from "./pages/Albums";
import ArtistDetail from "./pages/ArtistDetail";
import Artists from "./pages/Artists";
import Genres from "./pages/Genres";
import Grabber from "./pages/Grabber";
import Home from "./pages/Home";
import Library from "./pages/Library";
import Settings from "./pages/Settings";
import Statistics from "./pages/Statistics";
import TrackDetail from "./pages/TrackDetail";
import Tracks from "./pages/Tracks";

const root = ReactDOM.createRoot(document.querySelector("#application")!);
root.render(
    <BrowserRouter>
        <Routes>
            <Route element={<AppLayout />}>
                <Route index element={<Home />} />
                <Route path="/tracks" element={<Tracks />} />
                <Route path="/tracks/:id" element={<TrackDetail />} />
                <Route path="/albums" element={<Albums />} />
                <Route path="/albums/:id" element={<AlbumDetail />} />
                <Route path="/artists" element={<Artists />} />
                <Route path="/artists/:id" element={<ArtistDetail />} />
                <Route path="/genres" element={<Genres />} />
                <Route path="/grab" element={<Grabber />} />
                <Route path="/statistics" element={<Statistics />} />
                <Route path="/settings" element={<Settings />} />
                <Route path="/about" element={<About />} />
                <Route path="/library" element={<Library />} />
            </Route>
        </Routes>
    </BrowserRouter>
);
