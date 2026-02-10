import React, { Component } from 'react';
import axios from 'axios';
import '../components/Personalidades.css';

export default class Personalidades extends Component {
    state = {
        personalidades: []
    }

    componentDidMount() {
        axios.get('http://localhost:8000/api/personalidades')
            .then(res => {
                const personalidades = res.data.data.personalidades;
                this.setState({ personalidades })
            })
            .catch(err => {
                console.error('Erro ao buscar personalidades:', err);
            })
    }

    render() {
        return (
            <div>
                {this.state.personalidades.map((p, id) =>
                    <div className="CardPersonalidades" key={id}>
                        <h3>{p.Nome}</h3>
                        <p>{p.Historia}</p>
                    </div>)}
            </div>
        );
    }
}