import * as React from "react";
import * as ReactDOM from "react-dom/client";
import {BrowserRouter, Route, Routes} from "react-router-dom";
import About from "./pages/About";
import Home from "./pages/Home";
import Library from "./pages/Library";

const root = ReactDOM.createRoot(document.querySelector("#application")!);
root.render(
    <BrowserRouter>
        <Routes>
            <Route index element={<Home/>}/>
            <Route path="/about" element={<About/>}/>
            <Route path="/library" element={<Library/>}/>
        </Routes>
    </BrowserRouter>
);