<script>
  /** @type {import('./$types').PageData} */
  export let data;
</script>

<svelte:head>
  <title>My Projects</title>
  <meta name="description" content="A list of my software development projects." />
</svelte:head>

<section>
  <h1>My Projects</h1>

  {#if data.error}
    <p class="error">{data.error}</p>
  {:else if data.projects.length === 0}
    <p>No projects to display yet. Please check back soon!</p>
  {:else}
    <div class="project-grid">
      {#each data.projects as project (project.id)}
        <div class="project-card">
          <h2>{project.title}</h2>
          <p>{project.description}</p>
          {#if project.technologies}
            <div class="technologies">
              <strong>Technologies:</strong>
              <span>{project.technologies}</span>
            </div>
          {/if}
          {#if project.project_url}
            <a href={project.project_url} target="_blank" rel="noopener noreferrer" class="project-link">
              View Project &rarr;
            </a>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</section>

<style>
  h1 {
    color: #0070f3;
    border-bottom: 2px solid #eaeaea;
    padding-bottom: 0.5rem;
    margin-bottom: 1.5rem;
  }

  .project-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 1.5rem;
  }

  @media (min-width: 768px) {
    .project-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  .project-card {
    background: white;
    border: 1px solid #eaeaea;
    border-radius: 8px;
    padding: 1.5rem;
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
    transition: transform 0.2s ease-in-out, box-shadow 0.2s ease-in-out;
    display: flex;
    flex-direction: column;
  }

  .project-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 8px 12px rgba(0, 0, 0, 0.1);
  }

  .project-card h2 {
    margin-top: 0;
    font-size: 1.25rem;
    color: #0070f3;
  }

  .project-card p {
    flex-grow: 1;
    line-height: 1.6;
  }

  .technologies {
    font-size: 0.9rem;
    color: #555;
    margin: 1rem 0;
  }

  .technologies span {
    background-color: #f0f0f0;
    padding: 0.2rem 0.5rem;
    border-radius: 4px;
  }

  .project-link {
    color: #0070f3;
    text-decoration: none;
    font-weight: 500;
    align-self: flex-start;
  }

  .project-link:hover {
    text-decoration: underline;
  }

  .error {
    color: #e53e3e;
    background-color: #fff5f5;
    border: 1px solid #fc8181;
    padding: 1rem;
    border-radius: 8px;
  }
</style>
