import * as React from "react";
import * as ReactDOM from "react-dom/client";
import {BrowserRouter, Route, Routes} from "react-router-dom";
import AppLayout from "./components/AppLayout";
import About from "./pages/About";
import Albums from "./pages/Albums";
import Artists from "./pages/Artists";
import Genres from "./pages/Genres";
import Home from "./pages/Home";
import Library from "./pages/Library";
import Settings from "./pages/Settings";
import Statistics from "./pages/Statistics";
import Tracks from "./pages/Tracks";

const root = ReactDOM.createRoot(document.querySelector("#application")!);
root.render(
    <BrowserRouter>
        <Routes>
            <Route element={<AppLayout />}>
                <Route index element={<Home />} />
                <Route path="/tracks" element={<Tracks />} />
                <Route path="/albums" element={<Albums />} />
                <Route path="/artists" element={<Artists />} />
                <Route path="/genres" element={<Genres />} />
                <Route path="/statistics" element={<Statistics />} />
                <Route path="/settings" element={<Settings />} />
                <Route path="/about" element={<About />} />
                <Route path="/library" element={<Library />} />
            </Route>
        </Routes>
    </BrowserRouter>
);
