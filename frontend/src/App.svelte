<script>
  import { route } from './lib/router.svelte.js';
  import Home from './lib/pages/Home.svelte';
  import Sites from './lib/pages/Sites.svelte';
  import AddSite from './lib/pages/AddSite.svelte';
  import SiteSettings from './lib/pages/SiteSettings.svelte';
  import Timeline from './lib/pages/Timeline.svelte';
  import ChangeDetail from './lib/pages/ChangeDetail.svelte';

  const siteSettingsMatch = $derived(route.path.match(/^\/sites\/(\d+)\/settings$/));
  const timelineMatch = $derived(route.path.match(/^\/timeline\/(\d+)$/));
  const changeMatch = $derived(route.path.match(/^\/changes\/(\d+)$/));
</script>

{#if route.path === '/sites'}
  <Sites />
{:else if route.path === '/add-site'}
  <AddSite />
{:else if siteSettingsMatch}
  {#key siteSettingsMatch[1]}
    <SiteSettings siteId={siteSettingsMatch[1]} />
  {/key}
{:else if timelineMatch}
  {#key timelineMatch[1]}
    <Timeline siteId={timelineMatch[1]} />
  {/key}
{:else if changeMatch}
  {#key changeMatch[1]}
    <ChangeDetail changeId={changeMatch[1]} />
  {/key}
{:else}
  <Home />
{/if}
