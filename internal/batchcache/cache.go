package batchcache

type Cache struct{ values map[string][]string }

func New() *Cache { return &Cache{values: map[string][]string{}} }

func (c *Cache) Put(policyID string, names []string) { c.values[policyID] = names }

func (c *Cache) Get(policyID string) []string { return c.values[policyID] }
