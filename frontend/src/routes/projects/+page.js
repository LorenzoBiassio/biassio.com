/** @type {import('./$types').PageLoad} */
export async function load({ fetch }) {
  try {
    // This URL will need to be configured for production builds.
    // For local development, the Go backend server must be running on port 8080.
    const res = await fetch('http://localhost:8080/api/projects');

    if (!res.ok) {
      throw new Error(`Failed to fetch projects with status ${res.status}`);
    }

    const projects = await res.json();

    return {
      projects
    };

  } catch (e) {
    console.error(e);
    return {
      projects: [],
      error: 'Could not load projects. Is the backend server running?'
    };
  }
}
