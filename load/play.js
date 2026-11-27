// Load test: many players play today's puzzle at the same time, the way a browser would.
// Run with: make benchmark-latency (it starts the server for you).
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Counter } from 'k6/metrics';

const BASE = __ENV.BASE_URL || 'http://localhost:8080';
const QUESTIONS = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9]; // domain.Questions

export const options = {
  stages: [
    { duration: '20s', target: 50 }, // more and more players join
    { duration: '1m', target: 50 }, // 50 players at once
    { duration: '10s', target: 0 }, // players leave
  ],
  thresholds: {
    http_req_duration: ['p(95)<100'], // 95% of requests must take less than 100ms
    http_req_failed: ['rate<0.01'], // fewer than 1% of requests may fail
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'], // also print p99
};

// htmx sends this header with every click.
const HTMX = { headers: { 'HX-Request': 'true' } };

const shuffle = (a) => a.map((x) => [Math.random(), x]).sort((x, y) => x[0] - y[0]).map((x) => x[1]);
const think = () => sleep(1 + Math.random() * 3); // a player waits 1 to 4 seconds between clicks
const wins = new Counter('wins'); // games that ended with "You got it"
const ok = (res) => check(res, { 'status is 200': (r) => r.status === 200 });

// Each run of this function is one player playing one game. Each player has its own cookie.
export default function () {
  http.cookieJar().clear(BASE); // a new player every game
  const page = http.get(`${BASE}/`);
  ok(page);
  const puzzleMatch = page.body.match(/"puzzle": (\d+)/); // from hx-vals in index.html
  const dataMatch = page.body.match(/<script type="application\/json" id="data">(.*?)<\/script>/s);
  if (!check(page, { 'page has a puzzle': () => puzzleMatch && dataMatch })) return; // e.g. no puzzle today
  const puzzle = puzzleMatch[1];
  const data = JSON.parse(dataMatch[1]);
  const personIDs = data.people.map((p) => p.id); // the page lists everyone the player can guess
  think();

  // Ask 3 to 6 different questions.
  for (const q of shuffle(QUESTIONS).slice(0, 3 + Math.floor(Math.random() * 4))) {
    ok(http.post(`${BASE}/ask/${q}`, { puzzle }, HTMX));
    think();
  }

  // 1 in 5 players gives up. The rest guess until they are right.
  if (Math.random() < 0.2) {
    ok(http.post(`${BASE}/giveup`, { puzzle }, HTMX));
    return;
  }
  for (const person of shuffle(personIDs)) {
    const res = http.post(`${BASE}/guess`, { puzzle, person: String(person) }, HTMX);
    ok(res);
    if (res.body.includes('You got it')) {
      wins.add(1);
      return;
    }
    think();
  }
}
