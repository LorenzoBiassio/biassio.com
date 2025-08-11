<script>
  /** @type {import('./$types').PageData} */
  export let data;
</script>

<svelte:head>
  <title>My Demos</title>
  <meta name="description" content="A collection of my interactive web demos and experiments." />
</svelte:head>

<section>
  <h1>Interactive Demos</h1>
  <p>A playground for some of the interactive web experiments and tools I've built. Click on any card to see it in action.</p>

  {#if data.error}
    <p class="error">{data.error}</p>
  {:else if data.demos.length === 0}
    <p>No demos to display yet. Please check back soon!</p>
  {:else}
    <div class="demo-grid">
      {#each data.demos as demo (demo.id)}
        <a href={`/demos/${demo.id}`} class="demo-card">
          <h2>{demo.title}</h2>
          <p>{demo.description}</p>
          <span>View Demo &rarr;</span>
        </a>
      {/each}
    </div>
  {/if}
</section>

<style>
  h1 {
    color: #0070f3;
    border-bottom: 2px solid #eaeaea;
    padding-bottom: 0.5rem;
    margin-bottom: 1rem;
  }

  section > p {
    margin-bottom: 2rem;
  }

  .demo-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 1.5rem;
  }

  @media (min-width: 768px) {
    .demo-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  .demo-card {
    display: flex;
    flex-direction: column;
    background: white;
    border: 1px solid #eaeaea;
    border-radius: 8px;
    padding: 1.5rem;
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.05);
    transition: transform 0.2s ease-in-out, box-shadow 0.2s ease-in-out;
    text-decoration: none;
    color: inherit;
  }

  .demo-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 8px 12px rgba(0, 0, 0, 0.1);
  }

  .demo-card h2 {
    margin-top: 0;
    font-size: 1.25rem;
    color: #0070f3;
  }

  .demo-card p {
    flex-grow: 1;
    line-height: 1.6;
    color: #555;
  }

  .demo-card span {
    color: #0070f3;
    text-decoration: none;
    font-weight: 500;
    align-self: flex-start;
    margin-top: 1rem;
  }

  .error {
    color: #e53e3e;
    background-color: #fff5f5;
    border: 1px solid #fc8181;
    padding: 1rem;
    border-radius: 8px;
  }
</style>
