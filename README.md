# Themes for maptoposter

Custom themes found on GitHub for the [maptoposter](https://github.com/originalankur/maptoposter) Map To Poster program. 

See table below for the list of themes and where they were collected from.

## Using The Themes

* [maptoposter](https://github.com/originalankur/maptoposter): Add the file(s) to the ./themes directory of maptopposter to use.
	* Note that a forked version of this application was used to create the sample images
* [gomaptoposter](https://github.com/langhorst/gomaptoposter): Add the file(s) tot he ./assets/themes/ directory and build or use `go run`
* [gomaptoposter fork](https://github.com/weisnobody/gomaptoposter/tree/dev) 
	* Disclosure: This is my fork.  Working to get it finish my changes and submit a pull request
	* Enables adding themes without recompiling
	* With this repo on the local computer in the `~/working/maptoposter-themes/themes` directory, run: `./gomaptoposter theme add ~/working/maptoposter-themes/themes`
		* This will add the themes to the operating systems application directory for the app.

## Submitting Themes

* Create a pull request with the new theme(s) in the themes directory and optionally an updated README
* Submit an issue with the theme attached, in the body of the issue, or with the link to the source
* If the themes are in a different format but are using the same field names I can convert them if you are not able to

## Themes ##

For info on the content of the themes and what they look like, see: 

* [Palette View](palettes.html) for a web page with the colors defined in each theme.
* [Examples View](EXAMPLES.md) for a table with thumbnail example images and links to standard size images.
* Those two files created via `./tools/bin/examples all --city "Copenhagen"`

| File Name | Name | Description | Source |
|-----------|------|-------------|--------|
| ancient_woodland.json | Ancient Woodland | Deep forest greens and mossy textures for a lush canopy feel | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| arctic_frost.json | Arctic Frost | Pale blues and crisp whites for a frozen landscape look | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| arid_canyon.json | Arid Canyon | Dusty ochre and sun-scorched earth tones for desert landscapes | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| aurora_borealis.json | Aurora Borealis | Deep arctic night with soft aurora greens, teals, and violet glow | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| aurora_glow.json | Aurora Glow | Iridescent greens and pinks inspired by northern lights | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| autumn_whisper.json | Autumn Whisper | Burned oranges and deep ochre tints of fallen leaves | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| blade_runner.json | blade_runner_2019 | Blade Runner inspired smoggy neon city map | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| blueprint_classic.json | Blueprint Classic | Technical cyanotype style for an architectural, engineered feel | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| brutalist_concrete.json | Brutalist Concrete | Brutalist Concrete | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| bubblegum.json | Bubblegum | Bubble Gum Inspired | [EvanTechDev](https://github.com/EvanTechDev/MapToPoster/blob/main/src/themes.ts) |
| buildings.json | Buildings (Blueprint Lite) | Buildings-first styling with minimal supporting layers. | [wumingaizhou](https://github.com/wumingaizhou/map-to-poster-with-ai/tree/main/apps/backend/runtime-assets/themes-v1) |
| carbon_fiber.json | Carbon Fiber | Carbon Fiber | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| charcoal_sketch.json | Charcoal Sketch | The look of graphite on textured heavy-grain paper | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| chengde_forest.json | Grassland Fortress | Grassland Fortress | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| comaps.json | CoMaps | Creates maps that look like slightly simplified screenshot of the mobile app CoMaps (https://comaps.app) | [gedankenstuecke](https://github.com/gedankenstuecke/maptoposter/blob/theme-comaps/themes/comaps.json) |
| copper_patina2.json | Copper Patina | Aged bronze and oxidized turquoise for a weathered metal look | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| cotton_candy.json | Cotton Candy | Cotton Candy | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| cyber_glitch.json | Cyber Glitch | Electric purples and neon yellows for a digital future | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| cyber_noir.json | Cyber Noir | Dark background with vibrant neon stripe palette | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| cyberpunk_neon.json | Cyberpunk Neon | Cyberpunk Neon | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| dark_gold.json | Dark Gold | Luxurious dark background with warm gold accents | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| datong_coal.json | Datong Coal | Datong Shanxi - coal-black background evoking centuries of coal mining, ash-gray road network like cinders and soot, deep steel-blue waterways, smoldering ember text | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| deep_ocean.json | Deep Ocean | Dark navy depths and teal currents | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| desert_mirage.json | Desert Mirage | Sun-bleached sands and warm terracotta tones | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| desert_rose.json | Desert Rose | Desert Rose | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| emerald_valley.json | Emerald Valley | Lush mossy greens and deep forest tones | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| ethereal_ghost.json | Ethereal Ghost | Ultra-minimalist light greys and silvery whites | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| forest.json | Forest* | Deep greens and sage tones - organic botanical aesthetic | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| forest_moss.json | Forest Moss | Forest Moss | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| forest_shadow.json | Forest Shadow | Moody, deep evergreen tones with misty highlights | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| gilded_noir.json | Gilded Noir | Gilded Noir | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| glitch_purple.json | Glitch Purple | Glitch Purple | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| golden_era.json | Golden Era | Rich yellows and deep browns recalling classic cartography | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| gongga_glacial.json | Gongga Glacial | Garzê Tibetan Autonomous Prefecture Sichuan — deep midnight-blue glacial high altitude background, vivid glacier ice-blue waterways evoking meltwater from Gongga and Haizi Mountain snowfields, cool pale jade-green alpine meadow parks, silver-white glacial road network of ancient tea-horse caravan routes, crisp white text | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| grand_prix.json | Grand Prix Dark | High-contrast racing theme with midnight navy background and vibrant red track | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| grand_prix_dimmed.json | Grand Prix Dark (Dimmed) | High-contrast racing theme with midnight navy background and vibrant red track | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| grassland_blueprint.json | Grassland Blueprint | Inner Mongolian steppe as a blueprint — deep forest dark as the base, glowing grass-green roads from sunlit motorway shimmer down to shadowed meadow lanes | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| green_spaces.json | Green Spaces (Emerald) | Parks-first styling with subtle roads and water. | [wumingaizhou](https://github.com/wumingaizhou/map-to-poster-with-ai/tree/main/apps/backend/runtime-assets/themes-v1) |
| gta.json | GTA | GTA-style map theme with green land and high-contrast roads. Jamie Duk https://github.com/originalankur/maptoposter/issues/108 | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| guandi_red.json | Guandi Red | Yuncheng Shanxi — birthplace of Guan Yu, God of War and Commerce. Deep near-black background, vivid vermilion Guandi temple red water and parks, blazing golden road network evoking the legend of loyalty and righteousness, parchment gold text | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| hack01.json | Hack 01 | Vintage parchment map with terracotta roads, steel-blue water, and sage parks | [catman626](https://github.com/catman626/maptoposter/tree/main/themes) |
| haihe_night.json | Haihe Night Glow | Haihe Night Glow | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| japanese_ink.json | Japanese Ink* | Traditional ink wash inspired - minimalist with subtle red accent | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| jiangnan_ink.json | Jiangnan Ink | Traditional Chinese ink wash painting style - elegant grey tones with subtle blue accents inspired by Jiangnan water towns | [Enhacement 190](https://github.com/originalankur/maptoposter/issues/190) |
| jinshan_gold.json | Jinshan Gold | Taiyuan, Shanxi — deep vermilion-black background evoking ancient Jin culture and mountain temples, brilliant gold road network like sunset over the Taihang Mountains, crimson waterways echoing the Fen River | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| lavender_mist.json | Lavender Mist | Soft purples and muted greys - dreamy cartography | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| lavender_mists.json | Lavender Mist | Lavender Mist | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| lhasa_crimson.json | Lhasa Crimson | Chamdo Kham Tibet — deep ink-black high plateau night, vivid Potala Palace crimson-red waterways evoking the red walls of sacred temples, blazing golden road network of pilgrimage routes, mottled aged plaster patina texture, bright gold text | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| linocut.json | Linocut | Maximum contrast for relief printing - pure black roads and water on white, no midtones | [audhalbritter](https://github.com/audhalbritter/maptoposter/blob/feat/linocut-theme/themes/linocut.json) | 
| loess_gobi.json | Loess Gobi | Arid northwest China — bleached desert sand, sparse Gobi roads, warm sun over wide open land | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| loess_jin.json | Loess Jin | Jinzhong Shanxi — warm loess-earth dark background, organic mottled yellow-ochre patina evoking ancient rammed earth walls, deep indigo waterways, bright loess-yellow golden road network tracing Jin merchant routes, parchment text | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| lotus_heritage.json | Lotus Heritage | Baoding ancient capital — deep indigo ink night, warm amber lamplight on historic streets, lotus pond jade water, vermillion city gates | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| lushan_mist.json | Lushan Mist | Jiangxi Lushan mountain — ink-washed misty deep forest-green background, vivid verdant mountain park mass clearly visible as the mountain body, bright Poyang Lake cerulean waterways, soft mint-mist road network, crisp celadon text | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| mangrove_maze.json | Mangrove Maze | Murky swamp tones and brackish water for coastal wetlands | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| matcha_latte.json | Matcha Latte | Matcha Latte | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| mediterranean_summer.json | Mediterranean Summer | Mediterranean Summer | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| midnight_blue.json | Midnight Blue* | Deep navy background with gold/copper roads - luxury atlas aesthetic | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| midnight_neon.json | Midnight Neon | Black ink nights with neon accents for dramatic contrast | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| midnight_teal.json | Midnight Teal | Deep charcoal with refined teal and slate tones | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| min_river.json | Min River | Min River | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| ming_purple.json | Ming Dynasty Purple | Nanjing ancient capital — deep imperial purple night on the Purple Mountain, jade Xuanwu Lake water, Ming city wall silhouette, warm gold palace road veins | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| mint_fizz.json | Mint Fizz | Fresh minty pastels for a calm, modern map | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| mohe_subaraya.json | Mohe Subaraya | Old Japanese map circa 1860 Mohe Subaraya | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| mohe_subaraya_light.json | Mohe Subaraya | Old Japanese map circa 1860 Mohe Subaraya. PasikVN https://github.com/PasikVN/maptoposter | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| monochrome_pro.json | Monochrome Pro | Balanced greyscale for professional architectural maps | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| mountain_city.json | Mountain City | Chongqing misty mountain city — deep slate fog night, neon orange-red streets glowing through rain haze, Jialing River deep blue, hillside forest dark green | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| neon_noir.json | neurogrid | High-contrast cyberpunk cartography palette | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| night_drive.json | Night Drive | Dark background with brakelight accents | [twinjordan02](https://github.com/twinjordan02/maptoposter_new_theme/blob/main/themes/night_drive.json) |
| noir_lakes.json | Noir Lakes | Pure black background with highlighted cyan lakes, gold transport stations, and landmark markers - perfect for lake cities like Hyderabad | [koushikginjupally](https://github.com/koushikginjupally/maptoposter/blob/291fd757489255109ca5c3149ee216250d7b39da/themes/noir_lakes.json)
| nordic_frost.json | Nordic Frost | Nordic Frost | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| ocean_abyss.json | Ocean Abyss | Ocean Abyss | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| paper_heritage.json | Paper Heritage | Soft sepia tones and inked roads for vintage prints | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| pastel_dream.json | Pastel Dream* | Soft muted pastels with dusty blues and mauves - dreamy artistic aesthetic | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| peach_spring.json | Peach Spring | Peach Spring | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| putuo_zen.json | Putuo Zen | Buddhist island floating in Eastern Sea — ocean blue surrounds, golden temple paths glow on the island, bamboo forest green, jade bay waters | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| qinhuangdao_coast.json | Summer Beach | Summer Beach | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| red_alert.json | Red Alert | Red Alert | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| retro_synth.json | Retro Synth | 80s outrun aesthetic with neon magentas and electric blues | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| riverine_flow.json | Riverine Flow | Cool aquas and deep teals emphasizing the movement of water | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| road_network.json | Road Network (Classic) | Road hierarchy in grayscale with subtle land features. | [wumingaizhou](https://github.com/wumingaizhou/map-to-poster-with-ai/tree/main/apps/backend/runtime-assets/themes-v1) |
| royal_velvet.json | Royal Velvet | Deep regal purples paired with rich metallic gold | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| royal_velvets.json | Royal Velvet | Royal Velvet | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| rustic_clay.json | Rustic Clay | Earthy reds and warm oranges - sun-baked urban style | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| sakura.json | Sakura | Soft pink tones inspired by cherry blossoms | [Enhacement 190](https://github.com/originalankur/maptoposter/issues/190) |
| sakura_bloom.json | Sakura Bloom | Soft cherry blossom pinks and delicate cream tones | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| sakura_branch.json | Sakura Branch | Sakura Branch | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| shenzhen_tech.json | Shenzhen Tech | Shenzhen Bay Area innovation city — deep midnight navy night, electric cyan-teal tech grid streets, innovation corridor glow, Shenzhen Bay deep blue water | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| sichuan_spice.json | Sichuan Spice | Chengdu teahouse warmth — deep aged tea brown night, fiery Sichuan pepper roads glowing like lanterns, bamboo forest green parks, jade creek water | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| slate_aurora.json | Slate Aurora | Deep charcoal base with cool luminous accents for modern cities | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| solar_flare.json | Solar Flare | High-energy oranges and blacks inspired by sunspots | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| solarized_dark.json | Solarized Dark | Solarized Dark | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| soviet.json | Soviet | USSR-inspired theme - deep red background with golden accents and industrial tones | [Enhacement 190](https://github.com/originalankur/maptoposter/issues/190) |
| spring_youth.json | Spring Youth | Early spring in a youthful city — cherry blossom pinks, fresh lavender roads, soft spring morning light | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| steel_metropolis.json | Steel Metropolis | Cold slate and concrete greys for a modern cityscape aesthetic | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| steppe_silver.json | Steppe Silver | Inner Mongolian plateau at dawn — silver morning mist over vast grasslands, sage-grey roads stretching to the horizon, steel-blue steppe lakes, the feeling of wind turbines spinning in absolute silence | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| steppe_sky.json | Steppe Sky | Inner Mongolia Hohhot — bright fresh grass-green background, strong royal-blue waterways, warm cream road network for high contrast | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| sulfur_slate.json | Sulfur & Slate | Sulfur & Slate | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| sunset_blush.json | Sunset Blush | Warm pinks and corals mimicking a coastal sunset | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| taihu_ink.json | Taihu Ink | Wuxi Taihu lakeshore — deep navy sky, vivid deep-blue lake Taihu, rich forest green parks, jade-green road network evoking Jiangnan silk paths | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| tang_dynasty.json | Tang Dynasty | Xi'an ancient capital — deep cinnabar city walls at night, molten gold boulevard paths, jade pool water, verdant imperial garden parks | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| tengger_sand.json | Tengger Desert | Tengger Desert | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| terra_clay.json | Terra Clay | Terra Clay | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| terracotta.json | Terracotta* | Mediterranean warmth - burnt orange and clay tones on cream | [PasikVN](https://github.com/PasikVN/maptoposter/tree/master/themes) |
| tibetan_sky.json | Tibetan Sky | High-altitude Lhasa plateau — sky blue heaven meets pure grassland earth, crystalline cerulean roads, vivid blue rivers, a vertical split where altitude talks to soil | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| tropics.json | Tropics | Warm tropical vibes: turquoise sea, golden sand, coral accents | [Metaluca13](https://github.com/Metaluca13/maptoposter/tree/main/themes) |
| victoria_harbour.json | Victoria Harbour | Hong Kong harbour night — deep midnight indigo sky, warm amber neon grid streets, Victoria Harbour deep blue, East-West colonial glow | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| vintage_nautical.json | Vintage Nautical | Vintage Nautical | [ianho7](https://github.com/ianho7/maptoposter-online/blob/main/src/lib/types.ts) |
| volcanic_ash.json | Volcanic Ash | Deep charcoal and glowing embers - high drama style | [dimartarmizi](https://github.com/dimartarmizi/map-to-poster/blob/main/src/core/artistic-themes.js) |
| water.json | Water (Deep Blue) | Water-first styling with strong coastlines and subtle land detail. | [wumingaizhou](https://github.com/wumingaizhou/map-to-poster-with-ai/tree/main/apps/backend/runtime-assets/themes-v1) |
| winter_peaks.json | Winter Peaks | A windswept mountain city in deep winter — crisp ice blue roads, frozen lake water, pine-shadow green parks, cold pale snow sky | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| xiamen_sea.json | Garden on Sea | Garden on Sea | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |
| zhao_bronze.json | Zhao Bronze | Handan Warring States capital — deep dark olive-teal bg, organic mottled dark-umber patina texture, bright oxidized bronze-green motorways, warm golden-copper primaries | [LujiaJin](https://github.com/LujiaJin/city-map-poster/tree/main/themes) |

Names with an astrisk (`*`) are modified from the original with extra fields.

### Notes on the Table

* Naming convention was standardized on lowercase letters with underscores ("-") seperating words
* There were name conflicts:
  * `lavender_mists.json` and `royal_velvets.json` by ianho8 were original named `lavender_mist.json` and `royal_velvet.json`.
  * `copper_patina2.json` by dimartarmizi conflicted with the built in `copper_patina.json`
* Some of these were found in multiple repositories, but only the first one I ran across is referenced in the table unless the contents were different.
* Most of dimartarmizi's themes were missing the `ancient_woodland.json` value, but [lucamosca1](https://github.com/originalankur/maptoposter/issues/190) provided updates for most with that value.
* The above table is currently manually created.
  * After converting themes and placing them in a `tmp` directory
  	1. Grab the names and descriptions `egrep "name|description" tmp/*.json`
  	2. Copy the output to a text editor and do a regex search and replace:
  	  * Search: `tmp\/(.*.json): *"name": "(.*)",\ntmp\/.*.json: *"description": "(.*)",`
  	  * Replace: `| $1 | $2 | $3 | [<username>](<source of themes, file or directory path URL>) |`

## Tools

The tools directory has 3 related utilities.  See [tools/README.md](tools/README.md) for more information.

1. `./tools/script/generate.sh`: script to recreate the example posters
	* Note this currently uses forks of the original repositories
2. `./tools/bin/convert`: For converting themes from some of the non-standard formats seen to that used by maptoposter
3. `./tools/bin/examples`: For creating the palette.html / palette.jpg and EXAMPLES.md files.
	* The files in the repo were created with `./tools/bin/examples all --city "Copenhagen"`

## Repo

Because of the example images, the size of the repo is large.  When I initially tried pushing to GitHub it failed.  

* Do not commit a large number of example images in one commit.  If you do and the size exceeds 2 GB, it will fail on push to GitHub
  * See [Troubleshooting 2GB Push Limit](https://docs.github.com/en/get-started/using-git/troubleshooting-the-2-gb-push-limit))
  * Ask me how I know? :(
  * If you add a new city, or recreate a city's examples, commit the city's files in two batches, one for each quality setting.
  * If a lot more themes are added, we may also need to break the standard images into parts as well
    * With 112 themes and 3 cities, the the images folder was 2.7G.
* I split commits by city and the commits ranged from 730 Mib to 1.5 Gib