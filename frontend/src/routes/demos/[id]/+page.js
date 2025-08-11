/** @type {import('./$types').PageLoad} */
export async function load({ fetch, params }) {
  try {
    const res = await fetch(`http://localhost:8080/api/demos/${params.id}`);

    if (res.status === 404) {
      return {
        demo: null,
        error: 'This demo could not be found.'
      };
    }

    if (!res.ok) {
      throw new Error(`Failed to fetch demo with status ${res.status}`);
    }

    const demo = await res.json();

    return {
      demo
    };

  } catch (e) {
    console.error(e);
    return {
      demo: null,
      error: 'Could not load this demo. Is the backend server running?'
    };
  }
}
