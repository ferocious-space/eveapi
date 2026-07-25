# eveapi

EVE Online API Client

`make` regenerates the API client from ESI's OpenAPI 3.1 specification:

https://esi.evetech.net/meta/openapi.json

ESI versions the API by compatibility date rather than by route version. The
generated client is pinned to the date it was built against, exposed as
`esi.CompatibilityDate` and sent as the `X-Compatibility-Date` header on every
request. Regenerate to move to a newer date; available dates are listed at

https://esi.evetech.net/meta/compatibility-dates

Static data types in `sde/` are generated from

https://developers.eveonline.com/static-data/eve-online-static-data-latest-yaml.zip

this repository only contains generated client interfaces, notification helper
methods and generators

example authentication lib is located at

https://github.com/ferocious-space/evesso
