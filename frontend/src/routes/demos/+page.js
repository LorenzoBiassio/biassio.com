/** @type {import('./$types').PageLoad} */
export async function load({ fetch }) {
  try {
    // This URL will need to be configured for production builds.
    const res = await fetch('http://localhost:8080/api/demos');

    if (!res.ok) {
      throw new Error(`Failed to fetch demos with status ${res.status}`);
    }

    const demos = await res.json();

    return {
      demos
    };

  } catch (e) {
    console.error(e);
    return {
      demos: [],
      error: 'Could not load demos. Is the backend server running?'
    };
  }
}
