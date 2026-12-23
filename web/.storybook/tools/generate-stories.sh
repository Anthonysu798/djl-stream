#!/bin/sh

# Generate the custom Emoji story
node generate-emoji-story.mjs >../stories-category-doc-pages/Emoji.mdx

# Project image assets

node generate-image-story.mjs ../../public/img/ Images "DJL Stream/Frontend Assets/Images" "img" >../stories-category-doc-pages/Images.mdx
node generate-image-story.mjs ../../public/img/platformlogos/ "Social Platform Images" "DJL Stream/Frontend Assets/Social Platform Images" "img/platformlogos" >../stories-category-doc-pages/SocialPlatformImages.mdx
