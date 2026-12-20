// GENERATED from the Ganakix OpenAPI file, openapi.public.v1.json
// (API 0.6.0, spec fe6c875212091c5b). Do not edit by hand: it is regenerated when the API changes.

package ganakix

import "context"

// Ascendant: POST /ascendant, scope charts:read.
func (c *Client) Ascendant(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ascendant", nil, nil, body, opts)
}

// Ashtakavarga: POST /ashtakavarga, scope strength:read.
func (c *Client) Ashtakavarga(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ashtakavarga", nil, nil, body, opts)
}

// AshtakavargaPrastara: POST /ashtakavarga-prastara, scope strength:read.
func (c *Client) AshtakavargaPrastara(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ashtakavarga-prastara", nil, nil, body, opts)
}

// BaziAnimalYear: The year that begins at the Lichun of `lichun_year`, its pillar and the twelve animals' rows; `animal` keeps that animal's row only. POST /bazi/animal-year, scope bazi:read.
func (c *Client) BaziAnimalYear(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/animal-year", nil, nil, body, opts)
}

// BaziChart: The pillars, stems and branches, the day master, element counts, relations and luck pillars, read on the birth's local clock in true solar time. POST /bazi/chart, scope bazi:read.
func (c *Client) BaziChart(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/chart", nil, nil, body, opts)
}

// BaziDay: The day's pillar, its hours with the noble helper's marked, and tomorrow's day pillar with the chart's pillars it clashes with. POST /bazi/day, scope bazi:read.
func (c *Client) BaziDay(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/day", nil, nil, body, opts)
}

// BaziLunarCalendar: The lunar New Year that falls in the civil `year`, and each lunar month that holds a day of it: its lunar year's stem and branch, its number, whether it is a leap month, its first day (China Standard Time) and its length in days. POST /bazi/lunar-calendar, scope bazi:read.
func (c *Client) BaziLunarCalendar(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/lunar-calendar", nil, nil, body, opts)
}

// BaziMatch: Each side's day master and the relations between the two charts' pillars. POST /bazi/match, scope bazi:read.
func (c *Client) BaziMatch(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/match", nil, nil, body, opts)
}

// BaziMonths: The month pillars of the Chinese year that holds `at`, each with its relations to the chart. POST /bazi/months, scope bazi:read.
func (c *Client) BaziMonths(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/months", nil, nil, body, opts)
}

// BaziNow: The year, month, day and hour pillars of the moment `at` (default the moment of the request), with their relations to the chart. POST /bazi/now, scope bazi:read.
func (c *Client) BaziNow(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/now", nil, nil, body, opts)
}

// BaziSolarTerms: The 24 terms whose instant falls in the civil `year` on the clock of `timezone`, in time order. POST /bazi/solar-terms, scope bazi:read.
func (c *Client) BaziSolarTerms(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/solar-terms", nil, nil, body, opts)
}

// BaziYear: The Chinese year that holds `at` and its pillar's relations to the chart's pillars. POST /bazi/year, scope bazi:read.
func (c *Client) BaziYear(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bazi/year", nil, nil, body, opts)
}

// BhavaBala: Each house's strength in virupas and rupas, by its method; `notes` are codes. POST /bhava-bala, scope strength:read.
func (c *Client) BhavaBala(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bhava-bala", nil, nil, body, opts)
}

// BhavaChalit: The twelve bhavas by Sripati's midpoints, each with its sign and the grahas it holds. POST /bhava-chalit, scope charts:read.
func (c *Client) BhavaChalit(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bhava-chalit", nil, nil, body, opts)
}

// BhavaSpans: Each house's span, its sign and occupants, and the grahas that sit in another house by the Chalit. POST /bhava-spans, scope charts:read.
func (c *Client) BhavaSpans(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/bhava-spans", nil, nil, body, opts)
}

// BirthChart: POST /birth-chart, scope charts:read.
func (c *Client) BirthChart(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/birth-chart", nil, nil, body, opts)
}

// Catalog: The routes of this version with their methods and credit prices. GET /catalog, scope meta:read.
func (c *Client) Catalog(ctx context.Context, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "GET", "/catalog", nil, nil, nil, opts)
}

// ChartOverlays: For each sign, its Argala lines and whether a reverse Argala applies; and the Pachakadi roles, by their ids. POST /chart-overlays, scope charts:read.
func (c *Client) ChartOverlays(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/chart-overlays", nil, nil, body, opts)
}

// Compatibility: The eight kootas of two births, each with its score and the total out of 36, read from both Moons. POST /compatibility, scope compatibility:read.
func (c *Client) Compatibility(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/compatibility", nil, nil, body, opts)
}

// Dasha: POST /dasha, scope dasha:read.
func (c *Client) Dasha(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/dasha", nil, nil, body, opts)
}

// DashaSystem: The Mahadashas of the dasha named by `system`, from birth: lord or sign, years, start and end; `applies` is false where the system's own condition is not met. POST /dasha-system, scope dasha:read.
func (c *Client) DashaSystem(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/dasha-system", nil, nil, body, opts)
}

// DayRange: Each day from `from` for `days` days at the place, read for each birth. POST /day-range, scope panchanga:read.
func (c *Client) DayRange(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/day-range", nil, nil, body, opts)
}

// DayTimings: Each period of `date` (today without one) at the place, with its start and end on the place's clock. POST /day-timings, scope panchanga:read.
func (c *Client) DayTimings(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/day-timings", nil, nil, body, opts)
}

// DegreeSearch: The moments in `days` days from `from` when `graha` reaches `degree`, on the reader's clock. POST /degree-search, scope transit:read.
func (c *Client) DegreeSearch(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/degree-search", nil, nil, body, opts)
}

// DivisionalChart: POST /divisional-chart, scope charts:read.
func (c *Client) DivisionalChart(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/divisional-chart", nil, nil, body, opts)
}

// Eclipses: The next or previous eclipse, or every eclipse within a window, with its type, its greatest instant and its magnitudes. POST /eclipses, scope panchanga:read.
func (c *Client) Eclipses(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/eclipses", nil, nil, body, opts)
}

// Feedback: Store one rating of a route, with optional text, for the key's account. POST /feedback, scope meta:read.
func (c *Client) Feedback(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/feedback", nil, nil, body, opts)
}

// FineVargas: The Lagna and the nine grahas in each of the finer vargas, by sign. POST /fine-vargas, scope charts:read.
func (c *Client) FineVargas(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/fine-vargas", nil, nil, body, opts)
}

// GhatakFavorable: The Ghatak table row for the natal Moon sign, and the favourable signs with their lords and days. POST /ghatak-favorable, scope charts:read.
func (c *Client) GhatakFavorable(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ghatak-favorable", nil, nil, body, opts)
}

// HellenisticLotsCalculate: Each requested Lot's longitude and sign under the ruleset, reversed by sect where the ruleset says so. POST /hellenistic/lots/calculate, scope hellenistic:read.
func (c *Client) HellenisticLotsCalculate(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/lots/calculate", nil, nil, body, opts)
}

// HellenisticProfectionsAnnual: The profected sign and its lord, the lord of the year, for the year of life the target instant falls in. POST /hellenistic/profections/annual, scope hellenistic:read.
func (c *Client) HellenisticProfectionsAnnual(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/profections/annual", nil, nil, body, opts)
}

// HellenisticProfectionsTimeline: One profected sign and lord of the year per year of life, from `start_age` to `end_age`. POST /hellenistic/profections/timeline, scope hellenistic:read.
func (c *Client) HellenisticProfectionsTimeline(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/profections/timeline", nil, nil, body, opts)
}

// HellenisticReading: Sect, lots, the annual profection and zodiacal releasing at `at` (each technique on request), on the whole-sign chart. POST /hellenistic/reading, scope hellenistic:read.
func (c *Client) HellenisticReading(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/reading", nil, nil, body, opts)
}

// HellenisticRelationship: The birth's and the partner's whole-sign charts, sect and lots, side by side. POST /hellenistic/relationship, scope hellenistic:read.
func (c *Client) HellenisticRelationship(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/relationship", nil, nil, body, opts)
}

// HellenisticRulesets: Each ruleset id the Hellenistic routes take, shipped, reserved or rejected. GET /hellenistic/rulesets, scope hellenistic:read.
func (c *Client) HellenisticRulesets(ctx context.Context, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "GET", "/hellenistic/rulesets", nil, nil, nil, opts)
}

// HellenisticSect: The chart's sect and the sect light. POST /hellenistic/sect, scope hellenistic:read.
func (c *Client) HellenisticSect(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/sect", nil, nil, body, opts)
}

// HellenisticZodiacalReleasingActive: The period at each level, down to `through_level`, that the target instant falls in, released from the Lot asked. POST /hellenistic/zodiacal-releasing/active, scope hellenistic:read.
func (c *Client) HellenisticZodiacalReleasingActive(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/zodiacal-releasing/active", nil, nil, body, opts)
}

// HellenisticZodiacalReleasingTimeline: The periods down to `through_level` from `start_days` to `end_days` after birth, released from the Lot asked, at most `max_periods` of them. POST /hellenistic/zodiacal-releasing/timeline, scope hellenistic:read.
func (c *Client) HellenisticZodiacalReleasingTimeline(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/zodiacal-releasing/timeline", nil, nil, body, opts)
}

// Horary: The KP horary (prashna) chart for a number from the querent, cast for the moment and place asked. POST /horary, scope kp:read.
func (c *Client) Horary(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/horary", nil, nil, body, opts)
}

// Houses: POST /houses, scope charts:read.
func (c *Client) Houses(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/houses", nil, nil, body, opts)
}

// InduLagna: The Indu Lagna's sign and lord, with the Lagna's and the Moon's signs and the ninth signs it is counted from. POST /indu-lagna, scope charts:read.
func (c *Client) InduLagna(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/indu-lagna", nil, nil, body, opts)
}

// IshtaDevata: The Karakamsha and the twelfth from it, and the graha the Ishta devata is read from, by their ids. POST /ishta-devata, scope jaimini:read.
func (c *Client) IshtaDevata(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ishta-devata", nil, nil, body, opts)
}

// IshtaKashta: Each graha's Ishta and Kashta phala in virupas, from its exaltation and Chesta rays. POST /ishta-kashta, scope strength:read.
func (c *Client) IshtaKashta(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ishta-kashta", nil, nil, body, opts)
}

// JaiminiPoints: The Varnada Lagna, each graha's pada and the Pranapada; the Pranapada is null when `birth_time_exact` is false. POST /jaimini-points, scope jaimini:read.
func (c *Client) JaiminiPoints(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/jaimini-points", nil, nil, body, opts)
}

// KaalSarp: `present`, the rule it was read by, the direction, and Rahu's and Ketu's signs. POST /kaal-sarp, scope yoga:read.
func (c *Client) KaalSarp(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kaal-sarp", nil, nil, body, opts)
}

// Kalanala: The chakra's places and the grahas in each on `date`, against the birth chart. POST /kalanala, scope charts:read.
func (c *Client) Kalanala(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kalanala", nil, nil, body, opts)
}

// Kp: The Krishnamurti Paddhati chart of a birth: the cusps and planets with their star and sub lords. POST /kp, scope kp:read.
func (c *Client) Kp(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kp", nil, nil, body, opts)
}

// KpDasha: The KP Vimshottari periods of a birth, from the Moon's position in the KP frame. POST /kp-dasha, scope kp:read.
func (c *Client) KpDasha(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kp-dasha", nil, nil, body, opts)
}

// KpMoment: The ruling planets at the moment (now without one), by their ids. POST /kp-moment, scope kp:read.
func (c *Client) KpMoment(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kp-moment", nil, nil, body, opts)
}

// KpNodeSignification: The houses Rahu and Ketu signify by KP rules: their own placement, their star lord, their sign lord and the planets they conjoin or are aspected by. POST /kp-node-signification, scope kp:read.
func (c *Client) KpNodeSignification(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kp-node-signification", nil, nil, body, opts)
}

// KpPosition: For each sidereal longitude, its sign lord, star lord, sub lord and sub-sub lord. POST /kp-position, scope kp:read.
func (c *Client) KpPosition(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kp-position", nil, nil, body, opts)
}

// KpTransit: Each requested body's sidereal longitude at one instant with its KP sign, star, sub and sub-sub lords. POST /kp-transit, scope kp:read.
func (c *Client) KpTransit(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/kp-transit", nil, nil, body, opts)
}

// LalkitabChart: The Lal Kitab chart (houses and planets). POST /lalkitab/chart, scope lalkitab:read.
func (c *Client) LalkitabChart(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/lalkitab/chart", nil, nil, body, opts)
}

// LalkitabChartByHouses: A Lal Kitab chart from each of the nine planets placed by house. POST /lalkitab/chart-by-houses, scope lalkitab:read.
func (c *Client) LalkitabChartByHouses(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/lalkitab/chart-by-houses", nil, nil, body, opts)
}

// LalkitabVarshphal: The Lal Kitab year chart (varshphal) for the year of life running on `at` (35-year cycle; Saturn at year 1). POST /lalkitab/varshphal, scope lalkitab:read.
func (c *Client) LalkitabVarshphal(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/lalkitab/varshphal", nil, nil, body, opts)
}

// LocationAutocomplete: Place suggestions as the user types, proxied to the private Location service. GET /location/autocomplete, scope location:read.
func (c *Client) LocationAutocomplete(ctx context.Context, q any, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"limit", "country"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	values["q"] = q
	return c.call(ctx, "GET", "/location/autocomplete", nil, values, nil, opts)
}

// LocationPlaces: The place an earlier answer's `id` names (`geonames:<digits>`, or the bare digits), proxied to the private Location service. GET /location/places, scope location:read.
func (c *Client) LocationPlaces(ctx context.Context, placeID any, opts ...CallOption) (Envelope, error) {
	values := Query{}
	values["place_id"] = placeID
	return c.call(ctx, "GET", "/location/places", nil, values, nil, opts)
}

// LocationReverse: Coordinate to the nearest settlements, proxied to the private Location service; `distanceMeters` is to each settlement's centre, not to a street address. GET /location/reverse, scope location:read.
func (c *Client) LocationReverse(ctx context.Context, latitude any, longitude any, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"limit", "radius_m"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	values["latitude"] = latitude
	values["longitude"] = longitude
	return c.call(ctx, "GET", "/location/reverse", nil, values, nil, opts)
}

// LocationSearch: Forward place search, proxied to the private Location service. GET /location/search, scope location:read.
func (c *Client) LocationSearch(ctx context.Context, q any, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"limit", "country"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	values["q"] = q
	return c.call(ctx, "GET", "/location/search", nil, values, nil, opts)
}

// LocationTimezone: Coordinate to IANA zone, proxied to the private Location service. GET /location/timezone, scope location:read.
func (c *Client) LocationTimezone(ctx context.Context, latitude any, longitude any, opts ...CallOption) (Envelope, error) {
	values := Query{}
	values["latitude"] = latitude
	values["longitude"] = longitude
	return c.call(ctx, "GET", "/location/timezone", nil, values, nil, opts)
}

// MaitriTable: Each pair of grahas' relation, by their ids. POST /maitri-table, scope charts:read.
func (c *Client) MaitriTable(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/maitri-table", nil, nil, body, opts)
}

// Manglik: Whether Mars forms Mangal dosha in one chart, and the cancellation rules the chosen profile applies. POST /manglik, scope compatibility:read.
func (c *Client) Manglik(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/manglik", nil, nil, body, opts)
}

// MoonPhases: POST /moon-phases, scope panchanga:read.
func (c *Client) MoonPhases(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/moon-phases", nil, nil, body, opts)
}

// MoonSignMatching: The Koota facts that two Moon signs alone give. POST /moon-sign-matching, scope compatibility:read.
func (c *Client) MoonSignMatching(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/moon-sign-matching", nil, nil, body, opts)
}

// Muhurta: Rahu kalam, yamaganda, gulika kalam, abhijit, brahma, vijaya and nishita kala for the civil day of the instant at the place. POST /muhurta, scope muhurta:read.
func (c *Client) Muhurta(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/muhurta", nil, nil, body, opts)
}

// MuhurtaActDates: The dates in the next `days` days on which `act` is classically allowed at the place. POST /muhurta-act-dates, scope muhurta:read.
func (c *Client) MuhurtaActDates(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/muhurta-act-dates", nil, nil, body, opts)
}

// MuhurtaDates: The dates and windows for `activity` from `from`, checked against the people the occasion names (bride and groom, householder, traveller or child). POST /muhurta-dates, scope muhurta:read.
func (c *Client) MuhurtaDates(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/muhurta-dates", nil, nil, body, opts)
}

// MuhurtaSearch: Each occurrence of the named muhurta from the instant onward, within the window, at the place. POST /muhurta-search, scope muhurta:read.
func (c *Client) MuhurtaSearch(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/muhurta-search", nil, nil, body, opts)
}

// NakshatraMatrix: The chart's grahas by nakshatra, by their ids. POST /nakshatra-matrix, scope charts:read.
func (c *Client) NakshatraMatrix(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/nakshatra-matrix", nil, nil, body, opts)
}

// NameMatching: The Koota facts that the nakshatra padas of two names' first sounds give. POST /name-matching, scope compatibility:read.
func (c *Client) NameMatching(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/name-matching", nil, nil, body, opts)
}

// NameRead: Exactly one of: the one sound it opens with, the sounds the table leaves open, or none. POST /name-read, scope compatibility:read.
func (c *Client) NameRead(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/name-read", nil, nil, body, opts)
}

// NameSounds: The name sounds of the avakahada table, each with its nakshatra pada and sign. POST /name-sounds, scope compatibility:read.
func (c *Client) NameSounds(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/name-sounds", nil, nil, body, opts)
}

// Navatara: The nine taras counted from the Moon's nakshatra, with the nakshatras in each, by their ids. POST /navatara, scope charts:read.
func (c *Client) Navatara(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/navatara", nil, nil, body, opts)
}

// NextSkyEvents: From `from` (today without one): the coming phases and the next eclipse visible at the place. POST /next-sky-events, scope panchanga:read.
func (c *Client) NextSkyEvents(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/next-sky-events", nil, nil, body, opts)
}

// NumerologyCompatibility: Numerology compatibility facts of two people. POST /numerology/compatibility, scope numerology:read.
func (c *Client) NumerologyCompatibility(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/numerology/compatibility", nil, nil, body, opts)
}

// NumerologyCore: Core numbers (Chaldean by default, or Pythagorean). POST /numerology/core, scope numerology:read.
func (c *Client) NumerologyCore(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/numerology/core", nil, nil, body, opts)
}

// NumerologyCycles: Personal year, month and day cycles. POST /numerology/cycles, scope numerology:read.
func (c *Client) NumerologyCycles(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/numerology/cycles", nil, nil, body, opts)
}

// NumerologyEveryday: The number of a mobile, vehicle or house number. POST /numerology/everyday, scope numerology:read.
func (c *Client) NumerologyEveryday(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/numerology/everyday", nil, nil, body, opts)
}

// NumerologySpellings: Numbers of other spellings of a name. POST /numerology/spellings, scope numerology:read.
func (c *Client) NumerologySpellings(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/numerology/spellings", nil, nil, body, opts)
}

// NumerologyTopic: One further topic's numbers, by id: birth_chart (Chaldean); life_stages, essence, name_in_depth or karmic_numbers (Pythagorean). POST /numerology/topic, scope numerology:read.
func (c *Client) NumerologyTopic(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/numerology/topic", nil, nil, body, opts)
}

// OtherAfflictions: Each check's convention, whether it is present and, for the Pitra dosha, its level. POST /other-afflictions, scope yoga:read.
func (c *Client) OtherAfflictions(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/other-afflictions", nil, nil, body, opts)
}

// Panchanga: Tithi, vara, nakshatra, yoga and karana at one UTC instant. POST /panchanga, scope panchanga:read.
func (c *Client) Panchanga(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/panchanga", nil, nil, body, opts)
}

// PanchangaTransitions: The current tithi, vara, nakshatra, yoga and karana at the instant, and each change of them within the window, at the place. POST /panchanga-transitions, scope panchanga:read.
func (c *Client) PanchangaTransitions(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/panchanga-transitions", nil, nil, body, opts)
}

// PlanetaryEvents: The sign ingresses, retrograde and direct stations and conjunctions of one body within the window after the instant. POST /planetary-events, scope transit:read.
func (c *Client) PlanetaryEvents(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/planetary-events", nil, nil, body, opts)
}

// PlanetaryPositions: Sidereal (True Lahiri) ecliptic longitudes at one UTC instant, for the requested bodies or a default nine. POST /planetary-positions, scope charts:read.
func (c *Client) PlanetaryPositions(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/planetary-positions", nil, nil, body, opts)
}

// Prashna: The chart cast at `asked_at` at the place, and for the question's kind each verse's conditions, formed or not; never added up into a verdict. POST /prashna, scope charts:read.
func (c *Client) Prashna(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/prashna", nil, nil, body, opts)
}

// RegionalCalendars: The day in each regional calendar at the moment (now without one). POST /regional-calendars, scope panchanga:read.
func (c *Client) RegionalCalendars(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/regional-calendars", nil, nil, body, opts)
}

// RiseSet: The next occurrence of each requested event kind after the instant, at the place, within the search window; an event that does not occur in the window says why. POST /rise-set, scope panchanga:read.
func (c *Client) RiseSet(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/rise-set", nil, nil, body, opts)
}

// SadeSati: Whether Saturn, at the instant asked, is in sade sati from the natal Moon: the phase, the natal Moon sign and Saturn's house from the Moon. POST /sade-sati, scope transit:read.
func (c *Client) SadeSati(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/sade-sati", nil, nil, body, opts)
}

// SarvatobhadraRulesets: The Sarvatobhadra chakra rulesets. GET /sarvatobhadra/rulesets, scope sarvatobhadra:read.
func (c *Client) SarvatobhadraRulesets(ctx context.Context, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "GET", "/sarvatobhadra/rulesets", nil, nil, nil, opts)
}

// SaturnTransits: Saturn's house from the natal Moon at the instant asked, and whether that is ashtama, kantaka or ardhashtama shani. POST /saturn-transits, scope transit:read.
func (c *Client) SaturnTransits(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/saturn-transits", nil, nil, body, opts)
}

// Shadbala: POST /shadbala, scope strength:read.
func (c *Client) Shadbala(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/shadbala", nil, nil, body, opts)
}

// SolarCalendar: The Sun's sidereal sign as the solar month, the sankrantis within the window, the ayana and the ritu. POST /solar-calendar, scope panchanga:read.
func (c *Client) SolarCalendar(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/solar-calendar", nil, nil, body, opts)
}

// Status: The calling key's prefix, plan, daily and monthly quotas, per-minute rate and burst. GET /status, scope meta:read.
func (c *Client) Status(ctx context.Context, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "GET", "/status", nil, nil, nil, opts)
}

// TajikaMonthDay: The running Tajika month and day: each with its starts and ends on the birthplace's clock. POST /tajika-month-day, scope charts:read.
func (c *Client) TajikaMonthDay(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tajika-month-day", nil, nil, body, opts)
}

// TarotBirthCards: The cards of a birth date, by name. POST /tarot/birth-cards, scope tarot:read.
func (c *Client) TarotBirthCards(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tarot/birth-cards", nil, nil, body, opts)
}

// TarotCards: The 78 cards: ids and names. GET /tarot/cards, scope tarot:read.
func (c *Client) TarotCards(ctx context.Context, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"lang"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	return c.call(ctx, "GET", "/tarot/cards", nil, values, nil, opts)
}

// TarotCardsCardID: One card: its id and name. GET /tarot/cards/{card_id}, scope tarot:read.
func (c *Client) TarotCardsCardID(ctx context.Context, cardID string, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"lang"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	return c.call(ctx, "GET", "/tarot/cards/{card_id}", map[string]string{"card_id": cardID}, values, nil, opts)
}

// TarotDaily: One card for a date (today, UTC, when none is sent), fixed by the date and, when sent, the developer's seed: the same date and seed give the same card to anyone. POST /tarot/daily, scope tarot:read.
func (c *Client) TarotDaily(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tarot/daily", nil, nil, body, opts)
}

// TarotDraw: A spread drawn at random: each position's card id and name, and whether it lies reversed. POST /tarot/draw, scope tarot:read.
func (c *Client) TarotDraw(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tarot/draw", nil, nil, body, opts)
}

// TarotShuffle: count cards dealt from the 78 in order, each with whether it lies reversed. POST /tarot/shuffle, scope tarot:read.
func (c *Client) TarotShuffle(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tarot/shuffle", nil, nil, body, opts)
}

// TarotSpreads: The spreads: ids, and positions by number and key. GET /tarot/spreads, scope tarot:read.
func (c *Client) TarotSpreads(ctx context.Context, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"lang"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	return c.call(ctx, "GET", "/tarot/spreads", nil, values, nil, opts)
}

// TarotWeekCards: The week's card for each sign, by name. GET /tarot/week-cards, scope tarot:read.
func (c *Client) TarotWeekCards(ctx context.Context, query Query, opts ...CallOption) (Envelope, error) {
	values := Query{}
	for _, k := range []string{"date", "lang"} {
		if v, ok := query[k]; ok {
			values[k] = v
		}
	}
	return c.call(ctx, "GET", "/tarot/week-cards", nil, values, nil, opts)
}

// TenPoruthams: Each of the ten Poruthams for the bride and the groom, from their Moon nakshatras. POST /ten-poruthams, scope compatibility:read.
func (c *Client) TenPoruthams(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/ten-poruthams", nil, nil, body, opts)
}

// ThousandMoons: The day the thousandth Moon since birth is reached, on the place's clock. POST /thousand-moons, scope panchanga:read.
func (c *Client) ThousandMoons(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/thousand-moons", nil, nil, body, opts)
}

// TithiPravesha: The moment the Sun and Moon return to the birth tithi in `target_year` (the year running now without one), and its chart. POST /tithi-pravesha, scope charts:read.
func (c *Client) TithiPravesha(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tithi-pravesha", nil, nil, body, opts)
}

// Transit: The transiting planets at one instant, each with the house it occupies counted from the natal reference (the Moon by default) and its vedha. POST /transit, scope transit:read.
func (c *Client) Transit(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/transit", nil, nil, body, opts)
}

// TransitCalendar: Each change from `start` for `days` days, on the reader's clock, against the birth chart. POST /transit-calendar, scope transit:read.
func (c *Client) TransitCalendar(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/transit-calendar", nil, nil, body, opts)
}

// TransitEvents: The events of one planet's transit within a window, each with the sign entered, its house from the natal reference and the vedha that obstructs it. POST /transit-events, scope transit:read.
func (c *Client) TransitEvents(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/transit-events", nil, nil, body, opts)
}

// Upagraha: Gulika's and Mandi's longitudes and signs, and whether the birth is by day. POST /upagraha, scope charts:read.
func (c *Client) Upagraha(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/upagraha", nil, nil, body, opts)
}

// Varshaphala: The solar return of `target_year` (the year running now without one): its chart, Muntha and year lord; `matter_house` asks one life area. POST /varshaphala, scope charts:read.
func (c *Client) Varshaphala(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/varshaphala", nil, nil, body, opts)
}

// VastuMarmaRulesets: The Vastu marma rulesets. GET /vastu/marma/rulesets, scope vastu:read.
func (c *Client) VastuMarmaRulesets(ctx context.Context, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "GET", "/vastu/marma/rulesets", nil, nil, nil, opts)
}

// VastuRulesets: The Vastu rulesets. GET /vastu/rulesets, scope vastu:read.
func (c *Client) VastuRulesets(ctx context.Context, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "GET", "/vastu/rulesets", nil, nil, nil, opts)
}

// Vimsopaka: Each graha's strength out of 20 in each scheme; `notes` are codes. POST /vimsopaka, scope strength:read.
func (c *Client) Vimsopaka(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/vimsopaka", nil, nil, body, opts)
}

// VitalStars: The six special nakshatras from the birth star with the grahas in each at noon on `date`, and the birth grahas in a pushkara degree. POST /vital-stars, scope charts:read.
func (c *Client) VitalStars(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/vital-stars", nil, nil, body, opts)
}

// WesternComposite: The midpoint composite chart (Townley) and its aspects. POST /western/composite, scope western:read.
func (c *Client) WesternComposite(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/composite", nil, nil, body, opts)
}

// WesternDavison: The chart of the midpoint in time and place (Davison) and its aspects. POST /western/davison, scope western:read.
func (c *Client) WesternDavison(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/davison", nil, nil, body, opts)
}

// WesternDay: The Moon, Sun, Mercury, Venus and Mars across the birth chart on one local date. POST /western/day, scope western:read.
func (c *Client) WesternDay(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/day", nil, nil, body, opts)
}

// WesternGoodDays: The windows in `days` days from `start` that the electional rules mark for the matter. POST /western/good-days, scope western:read.
func (c *Client) WesternGoodDays(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/good-days", nil, nil, body, opts)
}

// WesternHorary: The horary chart for the moment and place, with the significators of the topic. POST /western/horary, scope western:read.
func (c *Client) WesternHorary(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/horary", nil, nil, body, opts)
}

// WesternLunarReturn: The return chart of the Moon to its natal longitude after `from`, compared with the birth chart. POST /western/lunar-return, scope western:read.
func (c *Client) WesternLunarReturn(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/lunar-return", nil, nil, body, opts)
}

// WesternMoon: The Moon's phase, sign, void-of-course and next phases at the instant. POST /western/moon, scope western:read.
func (c *Client) WesternMoon(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/moon", nil, nil, body, opts)
}

// WesternNatal: Planets, houses, angles, aspects, dignities and patterns of the birth chart, in the modern or the traditional layer. POST /western/natal, scope western:read.
func (c *Client) WesternNatal(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/natal", nil, nil, body, opts)
}

// WesternPeriods: The windows of the span that starts at `start`, across the birth chart. POST /western/periods, scope western:read.
func (c *Client) WesternPeriods(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/periods", nil, nil, body, opts)
}

// WesternProgressed: The secondary progressed chart (Leo) for `target_date` and its aspects to the birth chart. POST /western/progressed, scope western:read.
func (c *Client) WesternProgressed(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/progressed", nil, nil, body, opts)
}

// WesternSidereal: The birth chart, or a solar or lunar return, in the sidereal zodiac (Fagan-Bradley); `chart` picks `natal` (the default), `solar_return` (with `year`) or `lunar_return` (with `from` and `from_timezone`). POST /western/sidereal, scope western:read.
func (c *Client) WesternSidereal(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/sidereal", nil, nil, body, opts)
}

// WesternSignPair: Each sign's element, modality and traditional ruler, and the angle between the two signs (the same sign, sextile, square, trine, opposition or disjunct), in the tropical zodiac. POST /western/sign-pair, scope western:read.
func (c *Client) WesternSignPair(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/sign-pair", nil, nil, body, opts)
}

// WesternSkyNow: The planets' signs and motion at the instant. POST /western/sky-now, scope western:read.
func (c *Client) WesternSkyNow(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/sky-now", nil, nil, body, opts)
}

// WesternSkyYear: The year from `start`: the eclipses and retrograde periods, placed in the birth chart's houses. POST /western/sky-year, scope western:read.
func (c *Client) WesternSkyYear(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/sky-year", nil, nil, body, opts)
}

// WesternSolarReturn: The return chart (Morin) of the Sun to its natal longitude in `year`, compared with the birth chart. POST /western/solar-return, scope western:read.
func (c *Client) WesternSolarReturn(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/solar-return", nil, nil, body, opts)
}

// WesternSunSign: The tropical sign the Sun stands in at `datetime_utc`, with the sign's element, modality and traditional ruler, the Sun's longitude, and the exact UTC instants of the Sun's ingress into this sign and into the next one (for a birth on a cusp day). POST /western/sun-sign, scope western:read.
func (c *Client) WesternSunSign(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/sun-sign", nil, nil, body, opts)
}

// WesternSynastry: Each chart's aspects to the other (Leo's aspects and orbs) and each one's bodies in the other's houses. POST /western/synastry, scope western:read.
func (c *Client) WesternSynastry(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/synastry", nil, nil, body, opts)
}

// WesternTransits: The transit windows of 1 to 400 days from `start` to `end` across the birth chart. POST /western/transits, scope western:read.
func (c *Client) WesternTransits(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/transits", nil, nil, body, opts)
}

// Yogas: The yogas the engine evaluates for a birth chart. POST /yogas, scope yoga:read.
func (c *Client) Yogas(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/yogas", nil, nil, body, opts)
}

// YoginiDasha: The eight Yoginis' Mahadashas from birth: Yogini, lord, years, start and end, and the balance at birth. POST /yogini-dasha, scope dasha:read.
func (c *Client) YoginiDasha(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/yogini-dasha", nil, nil, body, opts)
}
