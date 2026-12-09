<template>
  <div class="action-button">
    <button @click="saveProduct" class="button">Save Product</button>
  </div>
  <br/>
  <div v-if="showValidationErrors" class="error">
    <br/>
    <ul v-for="error in validationErrors" :key="error">
      <li>{{ error }}</li>
    </ul>
  </div>
  <div class="product-form">
    <table>
      <tr>
        <td><label for="product-name">Name</label></td>
        <td><input id="product-name" placeholder="Product Name" v-model="product.name" /></td>
        <td></td>
      </tr>

      <tr>
        <td><label for="product-price">Price</label></td>
        <td><input id="product-price" placeholder="Product Price" v-model="product.price" type="number" step="0.01" /></td>
        <td></td>
      </tr>

      <tr>
        <td><label for="product-description">Description</label></td>
        <td>
          <textarea rows="8" id="product-description" placeholder="Product Description" v-model="product.description" />
          <input type="hidden" id="product-id" placeholder="Product ID" v-model="product.id" />
        </td>
        <td></td>
      </tr>

      <tr>
        <td><label for="product-image-text">Image</label></td>
        <td>
          <input id="product-image-text" placeholder="/placeholder.png" v-model="product.image" />
          <img v-if="product.image" :src="product.image" :alt="product.name || 'Product preview'" />
        </td>
        <td></td>
      </tr>
    </table>
  </div>
</template>

<script>
  const productServiceUrl = '/product/';
  
  async function readResponse(response) {
    const text = await response.text();
    let data;
    try { data = JSON.parse(text); } catch { data = {}; }
    if (!response.ok) {
      const message = data.detail || data.error;
      throw new Error(typeof message === 'string' ? message : 'Request failed (HTTP ' + response.status + ')');
    }
    return data;
  }

  export default {
    name: 'ProductForm',
    props: ['products'],
    emits: ['addProductsToList','updateProductInList'],
    data() {
      return {
        product: {
          id: 0,
          name: '',
          image: '/placeholder.png',
          description: '',
          price: 0.00
        },
        showValidationErrors: false
      }
    },
    mounted() {
      // if we're editing a product, get the product details
      if (this.$route.params.id) {
        // get the product from the products list
        const product = this.products.find(product => product.id == this.$route.params.id)
        // copy the product details into the product object
        this.product = Object.assign({}, product);
      }

    },
    computed: {
      validationErrors() {
        let errors = [];
        if (this.product.name.length === 0) {
          errors.push('Please enter a value for the name field');
        }

        if (this.product.description.length === 0) {
          errors.push('Please enter a value for the description field');
        }

        if (this.product.price <= 0) {
          errors.push('Please enter a value greater than 0 for the price field');
        }

        return errors;
      }
    },
    methods: {
      saveProduct() {
        if (this.validationErrors.length > 0) {
          this.showValidationErrors = true;
          return;
        }

        // default to updates
        let method = 'PUT';

        // get the path of the current request
        let path = this.$route.path;
        if (path.includes('add')) {
          method = 'POST';
        }

        // ensure product.price is not wrapped in quotes
        this.product.price = parseFloat(this.product.price);

        // upsert the product
        fetch(`${productServiceUrl}`, {
          method: method,
          headers: {
            'Content-Type': 'application/json'
          },
          body: JSON.stringify(this.product)
        })
          .then(readResponse)
          .then(product => {
            alert('Product saved successfully')            
            // update or add the product to the list
            if (method === 'PUT') {
              this.$emit('updateProductInList', this.product);
            } else {
              this.$emit('addProductsToList', product);
            }
            // route to product detail
            this.$router.push(`/product/${product.id}`);
          })
          .catch(error => {
            console.log(error)
            alert(error.message)
          })
      }
    }
  }
</script>

<style scoped>
ul {
  justify-content: center;
  list-style: none;
  margin: 0;
  padding: 0;
  width: 100%;
  color: #ff0000;
}

img {
  width: 100%;
}

table {
  border-collapse: collapse;
}

td {
  vertical-align: center;
  border: none;
}

.product-form {
  display: flex;
  justify-content: center;
}

.product-form input {
  padding: 5px;
  margin: 5px;
}

</style>