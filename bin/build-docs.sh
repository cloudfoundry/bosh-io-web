#!/bin/bash

set -e

if [ ! -d ./docs-bosh ]; then
  echo 'Automatically cloning docs-bosh...'
  git clone --recurse-submodules https://github.com/cloudfoundry/docs-bosh.git
fi

docker run --rm -it \
  -e GOOGLE_ANALYTICS_KEY \
  -v "${PWD}/docs-bosh:/docs" \
  -v "${PWD}/templates/docs:/site" \
  zensical/zensical:0.1.8 \
  build --site-dir=/site
