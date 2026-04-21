let imgArray= ["static/img/hand_rock.png", "static/img/hand_paper.png", "static/img/hand_scissors.png"]
function choose(x) {


  fetch("/play?choice=" + x)
    .then((response) => response.json())
    .then((data) => {
      console.log(data);

      if (x == "0") {
        document.getElementById("player_choice").innerText = "El jugador eligio PIEDRA"
      } else if (x == "1") {
        document.getElementById("player_choice").innerText = "El jugador eligio PAPEL"
      } else {
        document.getElementById("player_choice").innerText = "El jugador eligio TIJERA"
      }
      
      
      document.getElementById("computer_choice").innerText = data.computer_choice;

      document.getElementById("round_result").innerText = data.round_result;
      
      document.getElementById("round_message").innerText = data.message;
      document.getElementById("player_score").innerText = data.player_score;
      document.getElementById("computer_score").innerText = data.computer_score;      
      document.getElementById("img_computer").src = imgArray[data.computer_choice_int];
    });
}

/* 
{
    "message": "Buen trabajo!",
    "computer_choice": "Tijera",
    "round_result": "Gana el jugador",
    "computer_choice_int": 2,
    "computer_score": "10",
    "player_score": "10"
}
*/