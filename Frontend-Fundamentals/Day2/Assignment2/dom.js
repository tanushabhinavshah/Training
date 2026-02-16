// 1. Change text of an element on button click
const messageDiv = document.getElementById('message');
const changeBtn = document.getElementById('changeBtn');

changeBtn.addEventListener('click', () => {
    messageDiv.innerText = "Text changed successfully!";
});

// 2. Add a new list item dynamically
const list = document.getElementById('list');
const addItemBtn = document.getElementById('addItem');
let itemCount = 1;

addItemBtn.addEventListener('click', () => {
    itemCount++;
    const newItem = document.createElement('li');
    newItem.innerText = `Item ${itemCount}`;
    list.appendChild(newItem);
});

// 3. Remove an element from the DOM
const removeMe = document.getElementById('removeMe');
const removeBtn = document.getElementById('removeBtn');

removeBtn.addEventListener('click', () => {
    if (removeMe) {
        removeMe.remove();
    }
});

// 4. Display input value on screen while typing
const inputBox = document.getElementById('inputBox');
const output = document.getElementById('output');

inputBox.addEventListener('input', (event) => {
    // Both of these work:
    // output.innerText = event.target.value; 
    output.innerText = inputBox.value;
});