#!/bin/sh

if [ -z "--help" ]; then
  echo "$0 [all|go|python] [city] [all|web|standard]"
  echo "$0 with no parameters runs all" 
  echo "  city: primary, copenhagen, londan, marseille"
fi


DOAPP="all"
if [ ! -z "$1" ]; then
  DOAPP="$1"
fi

DOCITY="all"
if [ ! -z "$2" ]; then
  DOCITY="$2"
  if [ "$DOCITY" = "primary" ]; then
    DOCITY="copenhagen"
  fi
fi

DOQUAL="all"
if [ ! -z "$3" ]; then
  DOQUAL="$3"
fi

echo "$0 $DOAPP $DOCITY $DOQUAL"

if [ "$DOAPP" = "go" ] || [ "$DOAPP" = "all" ]; then
  cd ../gomaptoposter
  if [ "$DOCITY" = "all" ] || [ "$DOCITY" = "copenhagen" ]; then  
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "web" ]; then  
      go run . --city "Copenhagen" --country Denmark -d 10000      --mirror europe --quality web      -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/go/
    fi
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "standard" ]; then  
      go run . --city "Copenhagen" --country Denmark -d 10000      --mirror europe --quality standard -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/go/
    fi
  elif [ "$DOCITY" = "all" ] || [ "$DOCITY" = "london" ]; then  
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "web" ]; then  
      go run . --city "London" --country "United Kingdom" -d 15000 --mirror europe --quality web      -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/go/
    fi
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "standard" ]; then  
      go run . --city "London" --country "United Kingdom" -d 15000 --mirror europe --quality standard -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/go/
    fi
  elif [ "$DOCITY" = "all" ] || [ "$DOCITY" = "marseille" ]; then  
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "web" ]; then  
      go run . --city "Marseille" --country France -d 15000 --mirror europe --quality web      -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/go/
    fi
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "standard" ]; then  
      go run . --city "Marseille" --country France -d 15000 --mirror europe --quality standard -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/go/
    fi
  fi
elif [ "$DOAPP" = "python" ] || [ "$DOAPP" = "all" ]; then
  cd ../maptoposter
  if [ "$DOCITY" = "all" ] || [ "$DOCITY" = "copenhagen" ]; then  
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "web" ]; then  
      venv-m2p/bin/python3 create_map_poster.py --city "Copenhagen" --country Denmark -d 10000 --quality web      -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/python/web/
    fi
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "standard" ]; then  
      venv-m2p/bin/python3 create_map_poster.py --city "Copenhagen" --country Denmark -d 10000 --quality standard -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/python/standard/
    fi
  elif [ "$DOCITY" = "all" ] || [ "$DOCITY" = "london" ]; then  
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "web" ]; then  
      venv-m2p/bin/python3 create_map_poster.py --city "London" --country "United Kingdom" -d 15000 --quality web      -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/python/web/ 
    fi
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "standard" ]; then  
      venv-m2p/bin/python3 create_map_poster.py --city "London" --country "United Kingdom" -d 15000 --quality standard -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/python/standard/
    fi
  elif [ "$DOCITY" = "all" ] || [ "$DOCITY" = "marseille" ]; then  
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "web" ]; then  
      venv-m2p/bin/python3 create_map_poster.py --city "Marseille" --country "France" -d 15000 --quality web      -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/python/web/ 
    if [ "$DOQUAL" = "all" ] || [ "$DOQUAL" = "standard" ]; then  
      venv-m2p/bin/python3 create_map_poster.py --city "Marseille" --country "France" -d 15000 --quality standard -H 8 -W 8 --all-themes --themes-dir ../maptoposter-themes/themes --output-dir ../maptoposter-themes/sources/python/standard/      
  fi
fi
