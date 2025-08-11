<script>
  /** @type {import('./$types').PageData} */
  export let data;
</script>

<svelte:head>
  <title>{data.demo ? data.demo.title : 'Demo Not Found'}</title>
</svelte:head>

<section>
  {#if data.error}
    <p class="error">{data.error}</p>
  {:else if data.demo}
    <a href="/demos" class="back-link">&larr; Back to Demos</a>
    <h1>{data.demo.title}</h1>
    <p class="description">{data.demo.description}</p>

    <div class="iframe-container">
      <iframe src={data.demo.entry_file_path} title={data.demo.title} sandbox="allow-scripts allow-same-origin"></iframe>
    </div>
  {:else}
    <p>Loading demo...</p>
  {/if}
</section>

<style>
  h1 {
    margin-top: 1rem;
  }

  .back-link {
    display: inline-block;
    margin-bottom: 2rem;
    color: #555;
    text-decoration: none;
  }

  .back-link:hover {
    text-decoration: underline;
  }

  .description {
    line-height: 1.6;
    margin-bottom: 2rem;
  }

  .iframe-container {
    width: 100%;
    height: 60vh;
    min-height: 500px;
    border: 1px solid #eaeaea;
    border-radius: 8px;
    overflow: hidden; /* clips the iframe corners */
    background-color: white; /* shows a background while iframe loads */
  }

  iframe {
    width: 100%;
    height: 100%;
    border: none;
  }

  .error {
    color: #e53e3e;
    background-color: #fff5f5;
    border: 1px solid #fc8181;
    padding: 1rem;
    border-radius: 8px;
  }
</style>
