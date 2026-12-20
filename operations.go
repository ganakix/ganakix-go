// GENERATED from the Ganakix OpenAPI file, openapi.public.v1.json
// (API 0.5.0, spec 800f3d304920136e). Do not edit by hand: it is regenerated when the API changes.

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

// BirthChart: POST /birth-chart, scope charts:read.
func (c *Client) BirthChart(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/birth-chart", nil, nil, body, opts)
}

// Dasha: POST /dasha, scope dasha:read.
func (c *Client) Dasha(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/dasha", nil, nil, body, opts)
}

// DivisionalChart: POST /divisional-chart, scope charts:read.
func (c *Client) DivisionalChart(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/divisional-chart", nil, nil, body, opts)
}

// HellenisticReading: Sect, lots, the annual profection and zodiacal releasing at `at` (each technique on request), on the whole-sign chart. POST /hellenistic/reading, scope hellenistic:read.
func (c *Client) HellenisticReading(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/reading", nil, nil, body, opts)
}

// HellenisticRelationship: The birth's and the partner's whole-sign charts, sect and lots, side by side. POST /hellenistic/relationship, scope hellenistic:read.
func (c *Client) HellenisticRelationship(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/hellenistic/relationship", nil, nil, body, opts)
}

// Houses: POST /houses, scope charts:read.
func (c *Client) Houses(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/houses", nil, nil, body, opts)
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

// MoonPhases: POST /moon-phases, scope panchanga:read.
func (c *Client) MoonPhases(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/moon-phases", nil, nil, body, opts)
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

// Panchanga: Tithi, vara, nakshatra, yoga and karana at one UTC instant. POST /panchanga, scope panchanga:read.
func (c *Client) Panchanga(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/panchanga", nil, nil, body, opts)
}

// PlanetaryPositions: Sidereal (True Lahiri) ecliptic longitudes at one UTC instant, for the requested bodies or a default nine. POST /planetary-positions, scope charts:read.
func (c *Client) PlanetaryPositions(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/planetary-positions", nil, nil, body, opts)
}

// Shadbala: POST /shadbala, scope strength:read.
func (c *Client) Shadbala(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/shadbala", nil, nil, body, opts)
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

// TarotDraw: A spread drawn at random: each position's card id and name, and whether it lies reversed. POST /tarot/draw, scope tarot:read.
func (c *Client) TarotDraw(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/tarot/draw", nil, nil, body, opts)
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

// WesternSynastry: Each chart's aspects to the other (Leo's aspects and orbs) and each one's bodies in the other's houses. POST /western/synastry, scope western:read.
func (c *Client) WesternSynastry(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/synastry", nil, nil, body, opts)
}

// WesternTransits: The transit windows of 1 to 400 days from `start` to `end` across the birth chart. POST /western/transits, scope western:read.
func (c *Client) WesternTransits(ctx context.Context, body any, opts ...CallOption) (Envelope, error) {
	return c.call(ctx, "POST", "/western/transits", nil, nil, body, opts)
}
