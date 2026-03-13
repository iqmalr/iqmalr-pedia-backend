# IqmalrPedia - Elasticsearch Index Mapping

## 📋 Overview

| Property | Value |
|----------|-------|
| Service | Search Service |
| Elasticsearch Version | 8.x |
| URL | http://elasticsearch:9200 |
| Purpose | Product search, vendor search, autocomplete, aggregations |

---

## 📊 Indexes Overview

| Index | Purpose | Shards | Replicas |
|-------|---------|--------|----------|
| `products` | Product search & filtering | 2 | 1 |
| `vendors` | Vendor/store search | 1 | 1 |
| `categories` | Category autocomplete | 1 | 1 |
| `products_suggestions` | Product autocomplete suggestions | 1 | 1 |

---

## 1. Products Index

### Settings

```json
PUT /products
{
  "settings": {
    "number_of_shards": 2,
    "number_of_replicas": 1,
    "refresh_interval": "1s",
    "max_result_window": 10000,
    "analysis": {
      "analyzer": {
        "indonesian_analyzer": {
          "type": "custom",
          "tokenizer": "standard",
          "filter": [
            "lowercase",
            "indonesian_stop",
            "indonesian_stemmer",
            "asciifolding"
          ]
        },
        "product_name_analyzer": {
          "type": "custom",
          "tokenizer": "standard",
          "filter": [
            "lowercase",
            "word_delimiter",
            "indonesian_stop",
            "asciifolding"
          ]
        },
        "sku_analyzer": {
          "type": "custom",
          "tokenizer": "keyword",
          "filter": [
            "lowercase"
          ]
        },
        "ngram_analyzer": {
          "type": "custom",
          "tokenizer": "standard",
          "filter": [
            "lowercase",
            "edge_ngram_filter"
          ]
        }
      },
      "filter": {
        "indonesian_stop": {
          "type": "stop",
          "stopwords": [
            "yang", "dan", "di", "ke", "dari", "dengan", "untuk", "ini", "itu",
            "pada", "adalah", "juga", "akan", "atau", "tersebut", "dapat", "tidak",
            "seperti", "oleh", "sebagai", "dalam", "ada", "mereka", "kami", "anda"
          ]
        },
        "indonesian_stemmer": {
          "type": "stemmer",
          "language": "indonesian"
        },
        "edge_ngram_filter": {
          "type": "edge_ngram",
          "min_gram": 2,
          "max_gram": 20
        },
        "word_delimiter": {
          "type": "word_delimiter",
          "split_on_numerics": true,
          "split_on_case_change": true,
          "generate_word_parts": true,
          "generate_number_parts": true
        }
      }
    }
  }
}
```

### Mappings

```json
PUT /products/_mapping
{
  "properties": {
    "id": {
      "type": "keyword"
    },
    "vendor_id": {
      "type": "keyword"
    },
    "category_id": {
      "type": "keyword"
    },
    "category_ids": {
      "type": "keyword"
    },
    "name": {
      "type": "text",
      "analyzer": "product_name_analyzer",
      "search_analyzer": "indonesian_analyzer",
      "fields": {
        "keyword": {
          "type": "keyword",
          "ignore_above": 256
        },
        "completion": {
          "type": "completion",
          "analyzer": "simple",
          "preserve_separators": true,
          "preserve_position_increments": true,
          "max_input_length": 50
        },
        "ngram": {
          "type": "text",
          "analyzer": "ngram_analyzer"
        }
      }
    },
    "slug": {
      "type": "keyword"
    },
    "sku": {
      "type": "text",
      "analyzer": "sku_analyzer",
      "fields": {
        "keyword": {
          "type": "keyword"
        }
      }
    },
    "description": {
      "type": "text",
      "analyzer": "indonesian_analyzer"
    },
    "short_description": {
      "type": "text",
      "analyzer": "indonesian_analyzer"
    },
    "price": {
      "type": "scaled_float",
      "scaling_factor": 100,
      "coerce": true
    },
    "compare_price": {
      "type": "scaled_float",
      "scaling_factor": 100,
      "coerce": true
    },
    "discount_percentage": {
      "type": "float"
    },
    "stock": {
      "type": "integer"
    },
    "stock_status": {
      "type": "keyword"
    },
    "is_available": {
      "type": "boolean"
    },
    "status": {
      "type": "keyword"
    },
    "is_published": {
      "type": "boolean"
    },
    "is_featured": {
      "type": "boolean"
    },
    "category": {
      "properties": {
        "id": {
          "type": "keyword"
        },
        "name": {
          "type": "text",
          "analyzer": "indonesian_analyzer",
          "fields": {
            "keyword": {
              "type": "keyword"
            }
          }
        },
        "slug": {
          "type": "keyword"
        },
        "path": {
          "type": "keyword"
        }
      }
    },
    "vendor": {
      "properties": {
        "id": {
          "type": "keyword"
        },
        "name": {
          "type": "text",
          "analyzer": "indonesian_analyzer",
          "fields": {
            "keyword": {
              "type": "keyword"
            }
          }
        },
        "slug": {
          "type": "keyword"
        },
        "city": {
          "type": "keyword"
        },
        "rating_avg": {
          "type": "float"
        }
      }
    },
    "images": {
      "type": "nested",
      "properties": {
        "id": {
          "type": "keyword"
        },
        "url": {
          "type": "keyword",
          "index": false
        },
        "alt_text": {
          "type": "text",
          "index": false
        },
        "is_primary": {
          "type": "boolean"
        }
      }
    },
    "primary_image": {
      "properties": {
        "id": {
          "type": "keyword"
        },
        "url": {
          "type": "keyword",
          "index": false
        },
        "thumbnail": {
          "type": "keyword",
          "index": false
        },
        "medium": {
          "type": "keyword",
          "index": false
        }
      }
    },
    "variants": {
      "type": "nested",
      "properties": {
        "id": {
          "type": "keyword"
        },
        "name": {
          "type": "text",
          "analyzer": "indonesian_analyzer"
        },
        "sku": {
          "type": "keyword"
        },
        "price": {
          "type": "scaled_float",
          "scaling_factor": 100
        },
        "stock": {
          "type": "integer"
        },
        "is_available": {
          "type": "boolean"
        },
        "options": {
          "type": "object",
          "enabled": false
        }
      }
    },
    "attributes": {
      "type": "nested",
      "properties": {
        "key": {
          "type": "keyword"
        },
        "value": {
          "type": "text",
          "analyzer": "indonesian_analyzer",
          "fields": {
            "keyword": {
              "type": "keyword"
            }
          }
        }
      }
    },
    "tags": {
      "type": "keyword"
    },
    "rating_avg": {
      "type": "float"
    },
    "review_count": {
      "type": "integer"
    },
    "view_count": {
      "type": "integer"
    },
    "sold_count": {
      "type": "integer"
    },
    "weight": {
      "type": "float"
    },
    "weight_unit": {
      "type": "keyword"
    },
    "created_at": {
      "type": "date",
      "format": "strict_date_optional_time||epoch_millis"
    },
    "updated_at": {
      "type": "date",
      "format": "strict_date_optional_time||epoch_millis"
    },
    "published_at": {
      "type": "date",
      "format": "strict_date_optional_time||epoch_millis"
    }
  }
}
```

---

## 2. Vendors Index

### Settings & Mappings

```json
PUT /vendors
{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 1,
    "analysis": {
      "analyzer": {
        "vendor_name_analyzer": {
          "type": "custom",
          "tokenizer": "standard",
          "filter": [
            "lowercase",
            "asciifolding"
          ]
        }
      }
    }
  },
  "mappings": {
    "properties": {
      "id": {
        "type": "keyword"
      },
      "owner_id": {
        "type": "keyword"
      },
      "name": {
        "type": "text",
        "analyzer": "vendor_name_analyzer",
        "fields": {
          "keyword": {
            "type": "keyword"
          },
          "completion": {
            "type": "completion",
            "analyzer": "simple"
          }
        }
      },
      "slug": {
        "type": "keyword"
      },
      "description": {
        "type": "text",
        "analyzer": "indonesian"
      },
      "logo_url": {
        "type": "keyword",
        "index": false
      },
      "banner_url": {
        "type": "keyword",
        "index": false
      },
      "status": {
        "type": "keyword"
      },
      "is_verified": {
        "type": "boolean"
      },
      "business_type": {
        "type": "keyword"
      },
      "address": {
        "properties": {
          "city": {
            "type": "keyword"
          },
          "state": {
            "type": "keyword"
          },
          "country": {
            "type": "keyword"
          }
        }
      },
      "categories": {
        "type": "keyword"
      },
      "total_products": {
        "type": "integer"
      },
      "total_sales": {
        "type": "scaled_float",
        "scaling_factor": 100
      },
      "rating_avg": {
        "type": "float"
      },
      "total_reviews": {
        "type": "integer"
      },
      "response_time_avg": {
        "type": "float"
      },
      "fulfillment_rate": {
        "type": "float"
      },
      "created_at": {
        "type": "date"
      }
    }
  }
}
```

---

## 3. Categories Index

### Settings & Mappings

```json
PUT /categories
{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 1
  },
  "mappings": {
    "properties": {
      "id": {
        "type": "keyword"
      },
      "parent_id": {
        "type": "keyword"
      },
      "name": {
        "type": "text",
        "analyzer": "indonesian",
        "fields": {
          "keyword": {
            "type": "keyword"
          },
          "completion": {
            "type": "completion",
            "analyzer": "simple"
          }
        }
      },
      "slug": {
        "type": "keyword"
      },
      "description": {
        "type": "text",
        "analyzer": "indonesian"
      },
      "icon": {
        "type": "keyword",
        "index": false
      },
      "image_url": {
        "type": "keyword",
        "index": false
      },
      "level": {
        "type": "integer"
      },
      "path": {
        "type": "keyword"
      },
      "sort_order": {
        "type": "integer"
      },
      "is_active": {
        "type": "boolean"
      },
      "product_count": {
        "type": "integer"
      },
      "children": {
        "type": "nested",
        "properties": {
          "id": {
            "type": "keyword"
          },
          "name": {
            "type": "text"
          },
          "slug": {
            "type": "keyword"
          },
          "product_count": {
            "type": "integer"
          }
        }
      }
    }
  }
}
```

---

## 📝 Search Examples

### 1. Full-Text Product Search

```json
GET /products/_search
{
  "query": {
    "bool": {
      "must": [
        {
          "multi_match": {
            "query": "laptop gaming asus",
            "fields": [
              "name^3",
              "description^1",
              "category.name^2",
              "vendor.name^1.5",
              "tags^1"
            ],
            "type": "best_fields",
            "operator": "or",
            "fuzziness": "AUTO"
          }
        }
      ],
      "filter": [
        {
          "term": {
            "status": "active"
          }
        },
        {
          "term": {
            "is_published": true
          }
        },
        {
          "term": {
            "is_available": true
          }
        }
      ]
    }
  },
  "sort": [
    "_score",
    {
      "sold_count": {
        "order": "desc"
      }
    }
  ],
  "from": 0,
  "size": 20
}
```

### 2. Filtered Search with Aggregations

```json
GET /products/_search
{
  "query": {
    "bool": {
      "must": [
        {
          "match": {
            "name": "laptop"
          }
        }
      ],
      "filter": [
        {
          "range": {
            "price": {
              "gte": 5000000,
              "lte": 20000000
            }
          }
        },
        {
          "terms": {
            "category_id": ["cat-1", "cat-2"]
            }
        },
        {
          "term": {
            "is_available": true
          }
        }
      ]
    }
  },
  "aggs": {
    "categories": {
      "terms": {
        "field": "category_id",
        "size": 10
      }
    },
    "price_ranges": {
      "range": {
        "field": "price",
        "ranges": [
          { "to": 5000000, "key": "under_5m" },
          { "from": 5000000, "to": 10000000, "key": "5m_10m" },
          { "from": 10000000, "to": 20000000, "key": "10m_20m" },
          { "from": 20000000, "key": "above_20m" }
        ]
      }
    },
    "vendors": {
      "terms": {
        "field": "vendor_id",
        "size": 5
      }
    },
    "avg_rating": {
      "avg": {
        "field": "rating_avg"
      }
    },
    "price_stats": {
      "stats": {
        "field": "price"
      }
    }
  },
  "from": 0,
  "size": 20
}
```

### 3. Autocomplete Suggestions

```json
GET /products/_search
{
  "suggest": {
    "product_suggestions": {
      "prefix": "lap",
      "completion": {
        "field": "name.completion",
        "size": 10,
        "skip_duplicates": true,
        "fuzzy": {
          "fuzziness": 1
        }
      }
    }
  }
}
```

### 4. Search as You Type

```json
GET /products/_search
{
  "query": {
    "match_phrase_prefix": {
      "name": {
        "query": "laptop gam",
        "max_expansions": 10
      }
    }
  },
  "_source": ["id", "name", "slug", "price", "primary_image"],
  "size": 5
}
```

### 5. Vendor Search

```json
GET /vendors/_search
{
  "query": {
    "bool": {
      "must": [
        {
          "match": {
            "name": "elektronik"
          }
        }
      ],
      "filter": [
        {
          "term": {
            "status": "active"
          }
        }
      ]
    }
  },
  "sort": [
    {
      "rating_avg": {
        "order": "desc"
      }
    },
    {
      "total_sales": {
        "order": "desc"
      }
    }
  ]
}
```

### 6. Faceted Navigation

```json
GET /products/_search
{
  "query": {
    "bool": {
      "must": [
        {
          "match_all": {}
        }
      ],
      "filter": [
        {
          "term": {
            "status": "active"
          }
        }
      ]
    }
  },
  "aggs": {
    "all_categories": {
      "terms": {
        "field": "category_id",
        "size": 20,
        "order": {
          "_count": "desc"
        }
      },
      "aggs": {
        "category_name": {
          "terms": {
            "field": "category.name.keyword",
            "size": 1
          }
        }
      }
    },
    "price_histogram": {
      "histogram": {
        "field": "price",
        "interval": 1000000,
        "min_doc_count": 1
      }
    },
    "vendors": {
      "terms": {
        "field": "vendor_id",
        "size": 10
      },
      "aggs": {
        "vendor_name": {
          "terms": {
            "field": "vendor.name.keyword",
            "size": 1
          }
        }
      }
    },
    "ratings": {
      "range": {
        "field": "rating_avg",
        "ranges": [
          { "from": 4, "key": "4+" },
          { "from": 3, "to": 4, "key": "3-4" },
          { "from": 2, "to": 3, "key": "2-3" }
        ]
      }
    }
  },
  "size": 0
}
```

---

## 🔄 Index Management

### Create Index Alias

```json
POST /_aliases
{
  "actions": [
    {
      "add": {
        "index": "products",
        "alias": "products_active"
      }
    }
  ]
}
```

### Reindex (for schema changes)

```json
POST /_reindex
{
  "source": {
    "index": "products_old"
  },
  "dest": {
    "index": "products"
  }
}
```

### Delete Index

```json
DELETE /products
```

### Update Settings

```json
PUT /products/_settings
{
  "index": {
    "refresh_interval": "30s",
    "number_of_replicas": 0
  }
}
```

---

## 📊 Indexing Strategy

### Bulk Indexing

```json
POST /_bulk
{ "index": { "_index": "products", "_id": "product-uuid-1" } }
{ "id": "product-uuid-1", "name": "Laptop ASUS ROG", "price": 15000000, ... }
{ "index": { "_index": "products", "_id": "product-uuid-2" } }
{ "id": "product-uuid-2", "name": "Laptop MSI Gaming", "price": 18000000, ... }
```

### Partial Update

```json
POST /products/_update/product-uuid
{
  "doc": {
    "price": 14500000,
    "stock": 50,
    "updated_at": "2025-01-18T10:00:00Z"
  }
}
```

### Delete by Query

```json
POST /products/_delete_by_query
{
  "query": {
    "term": {
      "status": "deleted"
    }
  }
}
```

---

## 🔧 Index Templates

### Products Index Template

```json
PUT /_index_template/products_template
{
  "index_patterns": ["products*"],
  "template": {
    "settings": {
      "number_of_shards": 2,
      "number_of_replicas": 1
    }
  },
  "priority": 100
}
```

---

## 📈 Performance Optimization

### 1. Refresh Interval

```
# During bulk indexing, increase refresh interval
PUT /products/_settings
{
  "index": {
    "refresh_interval": "30s"
  }
}

# After indexing, set back to default
PUT /products/_settings
{
  "index": {
    "refresh_interval": "1s"
  }
}
```

### 2. Disable Replicas During Bulk Indexing

```json
PUT /products/_settings
{
  "index": {
    "number_of_replicas": 0
  }
}
```

### 3. Use Routing for Better Performance

```json
# Index with routing
PUT /products/_doc/product-uuid?routing=vendor-uuid
{
  "id": "product-uuid",
  "vendor_id": "vendor-uuid",
  ...
}

# Search with routing
GET /products/_search?routing=vendor-uuid
{
  "query": {
    "match_all": {}
  }
}
```

---

**Document Version:** 1.0.0
**Last Updated:** 2025-01-18
**Related Documents:** 
- [01-database-schema-overview.md](./01-database-schema-overview.md)
- [05-product-database.md](./05-product-database.md)
