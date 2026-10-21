const fs = require("fs");
const path = require("path");
const esbuild = require("esbuild");
const { sassPlugin } = require("esbuild-sass-plugin");

const brandImages = [
    "ntz_hero_logo.png",
    "ntz_icon.png",
    "ntz_nav_logo.png",
];

function copyBrandImages() {
    const destDir = path.join("public", "assets", "img");
    fs.mkdirSync(destDir, { recursive: true });
    for (const file of brandImages) {
        fs.copyFileSync(
            path.join("frontend", "assets", "img", file),
            path.join(destDir, file),
        );
    }
}

esbuild
    .build({
        entryPoints: ["frontend/Application.tsx", "frontend/style.scss"],
        outdir: "public/assets",
        bundle: true,
        //watch: true,
        minify: true,
        publicPath: "/assets/",
        loader: {
            ".svg": "file",
        },
        assetNames: "img/[name]-[hash]",
        plugins: [sassPlugin()],
    })
    .then(() => {
        copyBrandImages();
        console.log("⚡ Build complete! ⚡");
    })
    .catch((err) => {
        console.error(err);
        process.exit(1);
    });