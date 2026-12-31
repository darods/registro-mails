<template>
  <div id="wrapper">
    <nav id="navbar" class="navbar navbar-dark bg-dark">
      <div class="container-fluid">
        <a class="navbar-brand">Mamuro Email</a>
        <button class="btn btn-outline-success" type="button" @click="disminuir">Anterior</button>
        <button class="btn btn-outline-success" type="button" @click="aumentar">Siguiente</button>
        <p id="rango">mostrando datos [{{from}}, {{to}}]</p>
        <form class="d-flex" role="search" @submit.prevent="sendRequestReset">
          <input class="form-control me-2" type="search" placeholder="Buscar" aria-label="Buscar" v-model="message">
          <button class="btn btn-outline-success" type="submit">Buscar</button>
        </form>
      </div>
    </nav>

    <div id="content">
      <div id="tablediv" class="table-wrapper-scroll-y my-custom-scrollbar">
        <table id="tableResponses" class="table table-striped table-bordered table-sm">
          <thead>
            <tr>
              <th>Subject</th>
              <th>From</th>
              <th>To</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="todo in todos" :key="todo._id" @click="getMessage(todo._source)">
              <td>{{todo._source.Subject}}</td>
              <td>{{todo._source.From}}</td>
              <td>{{todo._source.To}}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div id="msgdiv" class="overflow-auto p-3 bg-light">{{msg}}</div>
    </div>
  </div>
</template>

<script>
  import axios from 'axios'

  const API_BASE = 'http://localhost:8081'
  const PAGE_SIZE = 20

  export default {
    data() {
      return {
        todos: [],
        msg: '',
        message: 'manipulated',
        from: 0,
        to: PAGE_SIZE
      }
    },
    mounted() {
      this.sendRequest(this.from, PAGE_SIZE)
    },
    methods: {
      getMessage(item) {
        this.msg = item.Message
      },
      sendRequestReset() {
        this.from = 0
        this.to = PAGE_SIZE
        this.msg = ''
        this.sendRequest(this.from, PAGE_SIZE)
      },
      sendRequest(from, maxResults) {
        const term = this.message || ''
        axios.get(API_BASE + '/api/getZincSearch', {
          params: { term, from, to: maxResults }
        })
          .then(response => {
            this.todos = Array.isArray(response.data) ? response.data : []
          })
          .catch(e => {
            console.log(e)
            this.todos = []
          })
      },
      aumentar() {
        this.from += PAGE_SIZE
        this.to = this.from + PAGE_SIZE
        this.msg = ''
        this.sendRequest(this.from, PAGE_SIZE)
      },
      disminuir() {
        if (this.from >= PAGE_SIZE) {
          this.from -= PAGE_SIZE
        } else {
          this.from = 0
        }
        this.to = this.from + PAGE_SIZE
        this.msg = ''
        this.sendRequest(this.from, PAGE_SIZE)
      }
    }
  }
</script>

<style>
#wrapper {
  width: 100%;
  min-height: 100vh;
  background-color: #fff;
}
#navbar {
  position: fixed;
  top: 0;
  width: 100%;
  z-index: 10;
}
#rango {
  color: #fff;
  margin: 0;
}
#content {
  display: flex;
  gap: 1rem;
  padding: 5.5rem 1rem 1rem;
}
#tablediv {
  width: 60%;
  height: calc(100vh - 7rem);
  overflow: auto;
}
#tableResponses {
  width: 100%;
}
#tablediv tr:hover {
  background-color: #e3f2fd;
  cursor: pointer;
}
#msgdiv {
  width: 40%;
  height: calc(100vh - 7rem);
  white-space: pre-wrap;
}
</style>
